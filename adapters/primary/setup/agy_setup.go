package setup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mem/domain"
)

// agyHookGroup conserva el nombre del grupo manual previo: reescribirlo lo
// reemplaza en su sitio y evita ejecutar los hooks dos veces.
const agyHookGroup = "gomemory-lifecycle"

// agyToolMatcher limita los hooks de herramienta a las que expand clasifica,
// más ask_question para el aviso de guardar decisiones (HCD-099).
const agyToolMatcher = "run_command|write_file|edit_file|invoke_subagent|ask_question"

func agyConfigDir(home string) string {
	return filepath.Join(home, ".gemini", "config")
}

func agyHookEntry(ref AgentRef, event string) map[string]any {
	return map[string]any{"type": "command", "command": ref.HookCommand + " hook agy " + event, "timeout": 15}
}

func agyToolHook(ref AgentRef, event, matcher string) []any {
	return []any{map[string]any{"matcher": matcher, "hooks": []any{agyHookEntry(ref, event)}}}
}

func agyLifecycleGroup(ref AgentRef) map[string]any {
	return map[string]any{
		"enabled":       true,
		"SessionStart":  []any{agyHookEntry(ref, "SessionStart")},
		"PreInvocation": []any{agyHookEntry(ref, "PreInvocation")},
		"PreToolUse":    agyToolHook(ref, "PreToolUse", agyToolMatcher),
		"PostToolUse":   agyToolHook(ref, "PostToolUse", "run_command"),
		"Stop":          []any{agyHookEntry(ref, "Stop")},
	}
}

// InstallAgyGlobal registra el MCP y los hooks de gomemory, repara skills.json y
// devuelve los archivos que cambió. Es idempotente y conserva lo ajeno.
func InstallAgyGlobal(home string, ref AgentRef, now time.Time) ([]string, error) {
	dir := agyConfigDir(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("crear %s: %w", dir, err)
	}
	edits := []struct {
		name  string
		apply func(map[string]any)
	}{
		{"mcp_config.json", func(doc map[string]any) {
			servers, _ := doc["mcpServers"].(map[string]any)
			if servers == nil {
				servers = map[string]any{}
			}
			servers["gomemory"] = map[string]any{"command": ref.MCPCommand, "args": ref.MCPArgs}
			doc["mcpServers"] = servers
		}},
		{"hooks.json", func(doc map[string]any) { doc[agyHookGroup] = agyLifecycleGroup(ref) }},
		{"skills.json", func(doc map[string]any) { repairAgySkillPaths(doc, home) }},
	}
	var changed []string
	for _, edit := range edits {
		path := filepath.Join(dir, edit.name)
		wrote, err := editAgyConfig(path, now, edit.apply)
		if err != nil {
			return changed, err
		}
		if wrote {
			changed = append(changed, path)
		}
	}
	return changed, nil
}

// UninstallAgyGlobal retira el MCP y los hooks de gomemory, con copia previa.
func UninstallAgyGlobal(home string, now time.Time) ([]string, error) {
	dir := agyConfigDir(home)
	edits := []struct {
		name  string
		apply func(map[string]any)
	}{
		{"mcp_config.json", func(doc map[string]any) {
			if servers, ok := doc["mcpServers"].(map[string]any); ok {
				delete(servers, "gomemory")
			}
		}},
		{"hooks.json", func(doc map[string]any) { delete(doc, agyHookGroup) }},
	}
	var changed []string
	for _, edit := range edits {
		path := filepath.Join(dir, edit.name)
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			continue
		}
		wrote, err := editAgyConfig(path, now, edit.apply)
		if err != nil {
			return changed, err
		}
		if wrote {
			changed = append(changed, path)
		}
	}
	return changed, nil
}

// repairAgySkillPaths convierte a absolutas las rutas de skills.json: agy 1.4.12
// descarta las que empiezan por ~ y solo lo registra en su log.
func repairAgySkillPaths(doc map[string]any, home string) {
	entries, ok := doc["entries"].([]any)
	if !ok {
		return
	}
	seen := map[string]bool{}
	repaired := make([]any, 0, len(entries))
	for _, entry := range entries {
		item, ok := entry.(map[string]any)
		if !ok {
			repaired = append(repaired, entry)
			continue
		}
		path, _ := item["path"].(string)
		if rest, tilde := strings.CutPrefix(path, "~/"); tilde {
			path = filepath.Join(home, rest)
			item["path"] = path
		}
		if seen[path] {
			continue
		}
		seen[path] = true
		repaired = append(repaired, item)
	}
	doc["entries"] = repaired
}

// editAgyConfig aplica edit y escribe solo si el contenido cambia. Un archivo
// inválido se rechaza sin tocarlo: reescribirlo perdería lo que contenga.
func editAgyConfig(path string, now time.Time, edit func(map[string]any)) (bool, error) {
	previous, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("leer %s: %w", path, err)
	}
	doc := map[string]any{}
	if len(bytes.TrimSpace(previous)) > 0 {
		if err := json.Unmarshal(previous, &doc); err != nil {
			return false, fmt.Errorf("%s no es JSON válido; se conserva intacto: %w", path, err)
		}
	}
	before, err := json.Marshal(doc)
	if err != nil {
		return false, err
	}
	edit(doc)
	after, err := json.Marshal(doc)
	if err != nil {
		return false, err
	}
	if bytes.Equal(before, after) {
		return false, nil
	}
	rendered, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return false, err
	}
	if len(previous) > 0 {
		backup := fmt.Sprintf("%s.bak-%s", path, now.Format("20060102-150405"))
		if err := os.WriteFile(backup, previous, 0o600); err != nil {
			return false, fmt.Errorf("copia previa de %s: %w", path, err)
		}
	}
	if err := WriteConfigFile(path, append(rendered, '\n')); err != nil {
		return false, fmt.Errorf("escribir %s: %w", path, err)
	}
	return true, nil
}

// agyVerifiedSeries son las series mayor.menor de agy cuyo contrato de hooks se
// observó en una sesión real, cada una con su evidencia (HCD-088, Q1). Un parche
// no cambia el contrato; una serie nueva sale como sin comprobar hasta que se
// observe y se añada aquí con su evidencia.
var agyVerifiedSeries = []struct{ series, evidence string }{
	{"1.4", "docs/evidence/hcd015/agy-native.md"},
	{"1.5", "docs/evidence/hcd100/agy-1.5.28.md"},
	{"1.6", "docs/evidence/hcd118/agy-1.6.0.md"},
}

// isAgyVersionCompatible dice si version pertenece a una serie comprobada.
func isAgyVersionCompatible(version string) bool {
	for _, v := range agyVerifiedSeries {
		if strings.HasPrefix(version, v.series+".") {
			return true
		}
	}
	return false
}

// agyVerifiedSummary nombra las series comprobadas y su evidencia para el detalle
// del doctor.
func agyVerifiedSummary() string {
	parts := make([]string, 0, len(agyVerifiedSeries))
	for _, v := range agyVerifiedSeries {
		parts = append(parts, v.series+".x ("+v.evidence+")")
	}
	return strings.Join(parts, ", ")
}

// agyVersionTimeout acota `agy --version` en el doctor. En caliente tarda
// ~0,15 s, pero el primer arranque en frío superó 500 ms y dejó la versión
// vacía (HCD-118, Q1).
var agyVersionTimeout = 2 * time.Second

func agyInstalledVersion() string {
	ctx, cancel := context.WithTimeout(context.Background(), agyVersionTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "agy", "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// InspectAgyEntry comprueba los hooks de agy y la versión con la que se
// observó su contrato. Sin integración instalada no hay nada que reparar.
func InspectAgyEntry(home, version string) domain.ActivationChannel {
	ch := domain.ActivationChannel{Arm: domain.ArmGomemory, Agent: "agy", Scope: domain.ScopeUser, Kind: domain.KindPlanEntry}
	path := filepath.Join(agyConfigDir(home), "hooks.json")
	data, err := os.ReadFile(path)
	switch {
	case err != nil || !bytes.Contains(data, []byte(agyHookGroup)):
		ch.State = domain.StateNotApplicable
		ch.Detail = "gomemory no está instalado en agy; actívalo con mem install --agents agy"
	case !bytes.Contains(data, []byte("hook agy PreInvocation")):
		ch.State = domain.StateOutdated
		ch.Detail = "grupo manual en " + path + "; reemplázalo con mem install --agents agy"
	case !agyExpandWired(home):
		// Mismo contrato que el instalador: un matcher anterior (sin
		// ask_question) dejaba sin aviso de decisiones y aun así salía OK
		// (HCD-101, H-04).
		ch.State = domain.StateOutdated
		ch.Detail = "hooks de gomemory incompletos o de otra versión en " + path + "; reaplícalos con mem install --agents agy"
	case !isAgyVersionCompatible(version):
		// Reinstalar no cambia la versión de agy: no hay comando que lo corrija.
		ch.State = domain.StateOutdated
		ch.NoRemedy = true
		ch.Detail = fmt.Sprintf("agy %q sin comprobar; contrato de hooks comprobado en %s. Hace falta observar esta serie en una sesión real", version, agyVerifiedSummary())
	default:
		ch.State = domain.StateOK
		ch.Detail = "hooks de gomemory en " + path + "; sin compresión automática de salidas ni aviso tras compactar"
	}
	return ch
}
