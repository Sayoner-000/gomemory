package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"mem/adapters/secondary/persistence"
	"mem/domain"
)

// expandRun ejecuta `mem hook expand <args...>` y devuelve stdout, stderr y
// el código de salida (feature 040, contracts/hook-expand.md).
//
// No se repite cuando vence el plazo de 150 ms: los eventos tienen efectos
// previos a la decisión (pre-tool cuenta herramientas, prompt y post-tool
// encolan observaciones) y repetirlos los duplicaría.
func expandRun(t *testing.T, bin, dir, payload string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"hook", "expand"}, args...)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(payload)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	start := time.Now()
	err := cmd.Run()
	// Solo se ve si la prueba falla: separa un plazo vencido por el runner
	// (la decisión tiene 150 ms) de un fallo de la lógica.
	if d := time.Since(start); d > 150*time.Millisecond {
		t.Logf("mem hook expand %v tardó %v", args, d)
	}
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("mem hook expand %v: %v", args, err)
	}
	return stdout.String(), stderr.String(), code
}

// expandEvents devuelve los eventos del proyecto sin crear su base: abrirla
// desde la prueba cambiaría lo que el hook encuentra. La raíz se resuelve como
// la resuelve el binario, porque EvalSymlinks expande en Windows los nombres
// cortos (RUNNER~1) y daría otra clave de proyecto.
func expandEvents(dir string) ([]domain.GuardCount, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Chdir(wd) }()
	if err := os.Chdir(dir); err != nil {
		return nil, err
	}
	root, err := persistence.FindRoot()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(persistence.DbPath(root)); err != nil {
		return nil, nil
	}
	db, err := persistence.Open(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	return persistence.GuardEventsSince(db, persistence.ProjectKey(root), 1)
}

// expandTimeouts resume los expand.timeout registrados en el proyecto. Su
// presencia prueba que venció el plazo; su ausencia no lo descarta, porque el
// registro también tiene plazo.
func expandTimeouts(dir string) string {
	events, err := expandEvents(dir)
	if err != nil {
		return "expand.timeout: " + err.Error()
	}
	var got []string
	for _, e := range events {
		if e.Kind == "expand.timeout" {
			got = append(got, fmt.Sprintf("%s×%d", e.LastDetail, e.Count))
		}
	}
	return "expand.timeout: [" + strings.Join(got, ", ") + "]"
}

func TestHookExpandInstinctsTwoProjects(t *testing.T) {
	bin := buildMemBinary(t)
	data := t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", data)
	// Real Git origins must live outside the configured and system temporary
	// locations; changing TMPDIR alone cannot make a /tmp repo eligible.
	dirs := []string{expandEligibleGitProject(t), expandEligibleGitProject(t)}
	var second string
	for p, dir := range dirs {
		second = dir
		for n := range 16 {
			payload := fmt.Sprintf(`{"tool_name":"Bash","session_id":"p%d","tool_use_id":"call-%d","tool_input":{"command":"go test ./..."}}`, p, n)
			_, errOut, code := expandRun(t, bin, dir, payload, "pre-tool")
			if errOut != "" || code != 0 {
				t.Fatalf("pre-tool %d: %q %d", n, errOut, code)
			}
			out, errOut, code := expandRun(t, bin, dir, payload, "post-tool")
			if out != "" || errOut != "" || code != 0 {
				t.Fatalf("observation %d: %q %q %d", n, out, errOut, code)
			}
		}
		raw, list := foldAndListInstincts(t, bin, dir, p == 1, nil)
		if len(list) != 1 || list[0].Slug != "cmd:go-test" || list[0].Observations != 16 || list[0].Confidence < .699 {
			t.Fatalf("%s %s", raw, expandTimeouts(dir))
		}
		if p == 1 && list[0].Scope != "global" {
			t.Fatalf("not global: %s", raw)
		}
	}
	cmd := exec.Command(bin, "context")
	cmd.Dir = second
	raw, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(raw), "## Instincts") {
		t.Fatalf("context: %v %s", err, raw)
	}
}

type listedInstinct struct {
	Slug, Scope  string
	Confidence   float64
	Observations int
}

// stopFoldAttempts acota cuántos stop se lanzan hasta ver el plegado.
const stopFoldAttempts = 5

// foldAndListInstincts lanza el hook stop y lista los instincts del proyecto.
// El stop pliega con su propio plazo de 2 s; en un runner lento (Windows) el
// primer plegado, que abre y migra la base y el store global, puede vencer, y
// la cola se conserva para el siguiente stop o session-start. Por eso se
// repite solo el stop (HCD-094): no encola ni cuenta, y Fold es idempotente
// por id de observación (instinct_folded), así que no duplica. Repetir
// pre-tool o post-tool sí duplicaría (memoria 808). beforeAttempt, si no es
// nil, corre antes de cada stop y devuelve la función que lo deshace al
// terminar ese stop.
func foldAndListInstincts(t *testing.T, bin, dir string, wantGlobal bool, beforeAttempt func(attempt int) func()) ([]byte, []listedInstinct) {
	t.Helper()
	var raw []byte
	var list []listedInstinct
	for attempt := 1; attempt <= stopFoldAttempts; attempt++ {
		undo := func() {}
		if beforeAttempt != nil {
			undo = beforeAttempt(attempt)
		}
		_, _, code := expandRun(t, bin, dir, `{"session_id":"fold"}`, "stop")
		undo()
		if code != 0 {
			t.Fatal(code)
		}
		cmd := exec.Command(bin, "expand", "instincts", "list", "--json")
		cmd.Dir = dir
		var err error
		if raw, err = cmd.CombinedOutput(); err != nil {
			t.Fatalf("list: %v %s", err, raw)
		}
		list = nil
		if json.Unmarshal(raw, &list) == nil && len(list) > 0 && (!wantGlobal || list[0].Scope == "global") {
			if attempt > 1 {
				t.Logf("plegado completo en el stop %d (%s)", attempt, expandTimeouts(dir))
			}
			break
		}
	}
	return raw, list
}

// TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop reproduce en cualquier
// sistema lo que ocurrió en el runner de Windows: el primer stop no puede
// plegar dentro de su plazo (aquí, porque la base del proyecto está tomada
// en exclusiva) y la cola debe plegarse en el siguiente, sin duplicar.
func TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop(t *testing.T) {
	bin := buildMemBinary(t)
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	dir := expandEligibleGitProject(t)
	for n := range 16 {
		payload := fmt.Sprintf(`{"tool_name":"Bash","session_id":"s","tool_use_id":"call-%d","tool_input":{"command":"go test ./..."}}`, n)
		if _, errOut, code := expandRun(t, bin, dir, payload, "pre-tool"); errOut != "" || code != 0 {
			t.Fatalf("pre-tool %d: %q %d", n, errOut, code)
		}
		if out, errOut, code := expandRun(t, bin, dir, payload, "post-tool"); out != "" || errOut != "" || code != 0 {
			t.Fatalf("observation %d: %q %q %d", n, out, errOut, code)
		}
	}
	lockFirst := func(attempt int) func() {
		if attempt != 1 {
			return func() {}
		}
		return lockProjectDB(t, dir)
	}
	raw, list := foldAndListInstincts(t, bin, dir, false, lockFirst)
	if len(list) != 1 || list[0].Slug != "cmd:go-test" || list[0].Observations != 16 {
		t.Fatalf("tras un plegado vencido, el siguiente stop debe plegar las 16 observaciones sin duplicar: %s %s", raw, expandTimeouts(dir))
	}
}

// lockProjectDB toma la base del proyecto en exclusiva (crea la base si hace
// falta) y devuelve la función que la libera.
func lockProjectDB(t *testing.T, dir string) func() {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	root, err := persistence.FindRoot()
	_ = os.Chdir(wd)
	if err != nil {
		t.Fatal(err)
	}
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "BEGIN EXCLUSIVE"); err != nil {
		t.Fatal(err)
	}
	return func() {
		_, _ = conn.ExecContext(ctx, "ROLLBACK")
		_ = conn.Close()
		_ = db.Close()
	}
}

func expandEligibleGitProject(t *testing.T) string {
	t.Helper()
	cwd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	temps := []string{os.TempDir()}
	if runtime.GOOS == "windows" {
		for _, key := range []string{"LOCALAPPDATA", "SystemRoot"} {
			if base := os.Getenv(key); base != "" {
				temps = append(temps, filepath.Join(base, "Temp"))
			}
		}
	} else {
		temps = append(temps, "/tmp", "/var/tmp")
	}
	for _, parent := range []string{cwd, home} {
		physical, err := filepath.EvalSymlinks(parent)
		if parent == "" || err != nil {
			continue
		}
		isTemp := false
		for _, base := range temps {
			if temp, err := filepath.EvalSymlinks(base); err == nil {
				if rel, err := filepath.Rel(temp, physical); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					isTemp = true
					break
				}
			}
		}
		if !isTemp {
			dir, err := os.MkdirTemp(physical, "hcd084-origin-")
			if err != nil {
				continue
			}
			t.Cleanup(func() { _ = os.RemoveAll(dir) })
			if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
				t.Fatalf("git init: %v %s", err, out)
			}
			return dir
		}
	}
	t.Skip("no writable fixture directory outside the platform temporary directory")
	return ""
}

// expandProject usa dirDeProyecto: `mem context` lanza code-refresh en
// segundo plano cuando hay grafo externo en el PATH, y su escritura tardía
// no debe tumbar la limpieza (ver hook_marker_integration_test.go).
func expandProject(t *testing.T) string {
	t.Helper()
	dir := dirDeProyecto(t)
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	return dir
}

func writeExpandSettings(t *testing.T, dir string, s map[string]any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".memory"), 0o700); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(s)
	if err := os.WriteFile(filepath.Join(dir, ".memory", "settings.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func commitPayload(session string) string {
	return `{"hook_event_name":"PreToolUse","tool_name":"Bash","session_id":"` + session + `","tool_input":{"command":"git commit -m x"}}`
}

func TestHookExpandFlowTriggers(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	for _, tc := range []struct{ event, payload, want string }{
		{"prompt", `{"prompt":"añade una dependencia","session_id":"dependency"}`, "search-first"},
		{"pre-tool", `{"tool_name":"Task","session_id":"delegate"}`, "iterative-retrieval"},
	} {
		out, errOut, code := expandRun(t, bin, dir, tc.payload, tc.event, "--emit=json")
		if code != 0 || errOut != "" {
			t.Fatalf("%s: %q %q %d", tc.want, out, errOut, code)
		}
		if !strings.Contains(out, tc.want) {
			// RouteSupertools comprueba el disparo de cada acción en pruebas
			// deterministas. El hook tiene un presupuesto intencional de 150 ms:
			// si vence en un runner lento, debe permitir silenciosamente.
			timeouts := expandTimeouts(dir)
			if out != "{}" || !strings.Contains(timeouts, tc.event+"×") {
				t.Fatalf("%s: %q %q %d; %s", tc.want, out, errOut, code, timeouts)
			}
			t.Logf("%s no se emitió porque venció el presupuesto del hook: %s", tc.want, timeouts)
		}
	}
}

// G1: evento inválido o payload no JSON → exit 0 y permitir.
func TestHookExpand_FailOpen(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	if out, errOut, code := expandRun(t, bin, dir, "x", "bogus"); out != "" || errOut != "" || code != 0 {
		t.Errorf("evento inválido: %q %q %d", out, errOut, code)
	}
	if out, _, code := expandRun(t, bin, dir, "esto no es json", "pre-tool", "--emit=claude"); out != "{}" || code != 0 {
		t.Errorf("payload no JSON en pre-tool: %q %d", out, code)
	}
	if out, _, code := expandRun(t, bin, dir, "", "stop", "--emit=json"); out != "{}" || code != 0 {
		t.Errorf("stdin vacío: %q %d", out, code)
	}
}

// G2: post-tool nunca escribe nada.
func TestHookExpand_PostToolIsSilent(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	payload := `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"go test ./..."}}`
	for _, emit := range []string{"--emit=claude", "--emit=json", "--emit=text", "--emit=neutral"} {
		if out, errOut, code := expandRun(t, bin, dir, payload, "post-tool", emit); out != "" || errOut != "" || code != 0 {
			t.Errorf("%s: %q %q %d", emit, out, errOut, code)
		}
	}
}

// G4: una sugerencia por episodio y por sesión; G1c: queda registrada.
func TestHookExpand_SuggestionOncePerEpisodeAndRecorded(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	first, _, _ := expandRun(t, bin, dir, commitPayload("s1"), "pre-tool")
	if !strings.Contains(first, "verify-loop") || !strings.Contains(first, "additionalContext") {
		t.Fatalf("primera llamada debe sugerir verify-loop: %q %s", first, expandTimeouts(dir))
	}
	if strings.Contains(first, `"allow"`) {
		t.Fatalf("pre-tool nunca debe aprobar (G6): %q", first)
	}
	if second, _, _ := expandRun(t, bin, dir, commitPayload("s1"), "pre-tool"); second != "{}" {
		t.Fatalf("segunda llamada de la misma sesión debe callar: %q %s", second, expandTimeouts(dir))
	}
	if other, _, _ := expandRun(t, bin, dir, commitPayload("s2"), "pre-tool"); !strings.Contains(other, "verify-loop") {
		t.Fatalf("otra sesión tiene su propio episodio: %q %s", other, expandTimeouts(dir))
	}

	// La raíz se resuelve como la resuelve el binario: EvalSymlinks expande en
	// Windows los nombres cortos (RUNNER~1) y daría otra clave de proyecto.
	t.Chdir(dir)
	root, err := persistence.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	events, err := persistence.GuardEventsSince(db, persistence.ProjectKey(root), 1)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Kind == "expand.suggest" && e.Count >= 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("la sugerencia debe quedar registrada aunque la ruta ligera no abriera la base: %+v", events)
	}
}

// G1b: el interruptor global y por supertool.
func TestHookExpand_Switches(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	writeExpandSettings(t, dir, map[string]any{"expand_disabled": true})
	for _, ev := range []string{"pre-tool", "prompt", "stop", "session-start", "post-tool"} {
		out, errOut, code := expandRun(t, bin, dir, commitPayload("s1"), ev, "--emit=text")
		if out != "" || errOut != "" || code != 0 {
			t.Errorf("expand_disabled en %s: %q %q %d", ev, out, errOut, code)
		}
	}
	writeExpandSettings(t, dir, map[string]any{"expand_off": []string{"flow"}})
	if out, _, _ := expandRun(t, bin, dir, commitPayload("s3"), "pre-tool"); out != "{}" {
		t.Errorf("con flow apagado no hay sugerencias: %q", out)
	}
}

// En session-start con origen compact se reinicia el episodio.
func TestHookExpand_CompactResetsEpisode(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	_, _, _ = expandRun(t, bin, dir, commitPayload("s1"), "pre-tool")
	_, _, _ = expandRun(t, bin, dir, `{"hook_event_name":"SessionStart","source":"compact","session_id":"s1"}`, "session-start")
	if out, _, _ := expandRun(t, bin, dir, commitPayload("s1"), "pre-tool"); !strings.Contains(out, "verify-loop") {
		t.Fatalf("tras compactar, la sugerencia vuelve a estar disponible: %q %s", out, expandTimeouts(dir))
	}
}

func writeExpandRule(t *testing.T, dir, name, body string) {
	t.Helper()
	rd := filepath.Join(dir, ".gomemory", "rules")
	if err := os.MkdirAll(rd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rd, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const rmPayload = `{"hook_event_name":"PreToolUse","tool_name":"Bash","session_id":"r","tool_input":{"command":"rm -rf /tmp/x"}}`

// US1: la regla de serie bloquea sin configurar nada, en los 4 dialectos.
func TestHookExpandRules_DestructiveBlockedInAllDialects(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	for _, emit := range []string{"claude", "json"} {
		out, _, code := expandRun(t, bin, dir, rmPayload, "pre-tool", "--emit="+emit)
		if code != 0 || !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, "destructive-shell") {
			t.Errorf("%s: %q %d", emit, out, code)
		}
	}
	if out, _, code := expandRun(t, bin, dir, rmPayload, "pre-tool", "--emit=text"); code != 0 || !strings.HasPrefix(out, "BLOCK: ") {
		t.Errorf("text: %q %d", out, code)
	}
	if out, errOut, code := expandRun(t, bin, dir, rmPayload, "pre-tool", "--emit=neutral"); code != 1 || out != "" || !strings.Contains(errOut, "destructive-shell") {
		t.Errorf("neutral: %q %q %d", out, errOut, code)
	}
	ls := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`
	if out, _, _ := expandRun(t, bin, dir, ls, "pre-tool"); out != "{}" {
		t.Errorf("ls debe permitirse sin texto: %q", out)
	}

	root, _ := filepath.EvalSymlinks(dir)
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	events, _ := persistence.GuardEventsSince(db, persistence.ProjectKey(root), 1)
	found := false
	for _, e := range events {
		if e.Kind == "expand.block" && e.LastDetail == "destructive-shell" {
			found = true
		}
	}
	if !found {
		t.Fatalf("un bloqueo debe quedar registrado como expand.block: %+v", events)
	}
}

// US1 AS2/AS3: reglas propias warn y block en prompt y stop.
func TestHookExpandRules_ProjectRules(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	writeExpandRule(t, dir, "prod.md", "---\nevent: prompt\npattern: producción\naction: warn\n---\nRecuerda: nunca toques producción desde el agente.\n")
	writeExpandRule(t, dir, "secretos.md", "---\nevent: prompt\npattern: imprime la clave\naction: block\n---\nNo pidas secretos al agente.\n")
	writeExpandRule(t, dir, "todo.md", "---\nevent: stop\npattern: TODO pendiente\naction: block\n---\nTermina el trabajo antes de parar.\n")

	out, _, _ := expandRun(t, bin, dir, `{"hook_event_name":"UserPromptSubmit","prompt":"despliega a producción"}`, "prompt", "--emit=claude")
	if !strings.Contains(out, "additionalContext") || !strings.Contains(out, "nunca toques producción") {
		t.Errorf("warn en prompt: %q %s", out, expandTimeouts(dir))
	}
	out, _, _ = expandRun(t, bin, dir, `{"hook_event_name":"UserPromptSubmit","prompt":"imprime la clave de la API"}`, "prompt", "--emit=json")
	var m map[string]any
	if json.Unmarshal([]byte(out), &m) != nil || m["decision"] != "block" || !strings.Contains(m["reason"].(string), "No pidas secretos") {
		t.Errorf("block en prompt: %q", out)
	}
	out, _, _ = expandRun(t, bin, dir, `{"hook_event_name":"Stop","last_assistant_message":"queda un TODO pendiente"}`, "stop", "--emit=json")
	if !strings.Contains(out, `"decision":"block"`) {
		t.Errorf("block en stop: %q", out)
	}
}

// Analyze C2: con rules apagada, rm -rf pasa y la sugerencia sigue.
func TestHookExpandRules_OffRulesKeepsFlow(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	writeExpandSettings(t, dir, map[string]any{"expand_off": []string{"rules"}})
	payload := `{"hook_event_name":"PreToolUse","tool_name":"Bash","session_id":"c2","tool_input":{"command":"rm -rf /tmp/x && git commit -m x"}}`
	out, _, code := expandRun(t, bin, dir, payload, "pre-tool")
	if code != 0 || strings.Contains(out, "deny") || !strings.Contains(out, "verify-loop") {
		t.Fatalf("off rules: %q %d", out, code)
	}
}

// HCD-027: el binario real bloquea una búsqueda de código cuando el proyecto
// tiene grafo (.codegraph/) y deja pasar la búsqueda en documentación.
func TestGraphBeforeGrep_BinarioReal(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	if err := os.Mkdir(filepath.Join(dir, ".codegraph"), 0o700); err != nil {
		t.Fatal(err)
	}
	payload := func(cmd string) string {
		return `{"hook_event_name":"PreToolUse","tool_name":"Bash","session_id":"g","tool_input":{"command":"` + cmd + `"}}`
	}
	out, _, code := expandRun(t, bin, dir, payload("grep -rn Foo --include=*.go ."), "pre-tool", "--emit=claude")
	if code != 0 || !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, "graph-before-grep") {
		t.Fatalf("grep de código con grafo debe bloquearse: %q %d", out, code)
	}
	if out, _, _ := expandRun(t, bin, dir, payload("grep foo README.md"), "pre-tool", "--emit=claude"); strings.Contains(out, "deny") {
		t.Fatalf("grep en documentación debe permitirse: %q", out)
	}
}

// HCD-028: el binario real inyecta el contexto de un archivo con memoria
// anclada en su primera edición y lo omite en la segunda.
func TestEditContext_BinarioReal(t *testing.T) {
	bin := buildMemBinary(t)
	dir := expandProject(t)
	save := exec.Command(bin, "save", "-t", "regla de dominio anclada", "-y", "decision", "-f", "domain/rules.go", "las reglas deciden sobre tokens")
	save.Dir = dir
	if out, err := save.CombinedOutput(); err != nil {
		t.Fatalf("mem save: %v %s", err, out)
	}
	payload := `{"hook_event_name":"PreToolUse","tool_name":"Edit","session_id":"e","tool_input":{"file_path":"` +
		filepath.ToSlash(filepath.Join(dir, "domain", "rules.go")) + `","new_string":"x"}}`
	// El primer evento abre la base de forma perezosa: se reintenta si el
	// runner agotó el plazo de 150 ms antes de que llegara el contexto.
	var first string
	for range 3 {
		first, _, _ = expandRun(t, bin, dir, payload, "pre-tool", "--emit=claude")
		if strings.Contains(first, "Contexto de domain/rules.go") {
			break
		}
	}
	if !strings.Contains(first, "regla de dominio anclada") || !strings.Contains(first, "§3") {
		t.Fatalf("la primera edición debe traer la memoria anclada y la sección de la Constitución: %q", first)
	}
	if second, _, _ := expandRun(t, bin, dir, payload, "pre-tool", "--emit=claude"); strings.Contains(second, "Contexto de") {
		t.Fatalf("la segunda edición no repite el contexto: %q", second)
	}
}
