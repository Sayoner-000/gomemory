package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// codexHook declara un enganche del ciclo de vida de gomemory en Codex: el
// evento de su config.toml, el filtro de orígenes y el subcomando `mem hook`
// que lo implementa.
//
// Es el equivalente de claudeHookEvents para el dialecto de Codex. Se limita a
// los eventos que Codex expone de verdad: declarar uno que nunca dispara
// produciría un fallo silencioso, justo lo que el registro de capacidades
// existe para impedir.
//
// «De verdad» significa comprobado en una sesión interactiva, no leído en la
// documentación ni deducido del binario. Esta tabla dijo durante varias
// versiones que Codex solo exponía SessionStart y Stop, y era falso:
// UserPromptSubmit dispara y su stdout llega al modelo como contexto. Nadie lo
// notó porque una capacidad declarada ausente no la vuelve a mirar nadie.
//
// `codex exec` NO ejecuta hooks —ninguno, tampoco SessionStart—, así que
// cualquier verificación futura de esta tabla exige sesión interactiva.
type CodexHook struct {
	Event   string
	Matcher string
	Sub     string
	// Emit fija el dialecto de salida. Stop y UserPromptSubmit de Codex exigen
	// JSON incluso cuando no hay contexto que inyectar.
	Emit string
	// Agent identifica al host en hooks cuyo comando comparten varios agentes
	// (HCD-076): session-start es el mismo en Claude Code y en Codex.
	Agent string
}

// codexGomemoryHooks es el ciclo mínimo que hace que Codex ejerza memoria y no
// solo pueda consultarla: contexto al arrancar, recuperación tras compactar, y
// registro determinista de la actividad al cerrar cada turno.
var codexGomemoryHooks = []CodexHook{
	{Event: "SessionStart", Matcher: "startup|resume|clear", Sub: "session-start", Agent: "codex"},
	{Event: "SessionStart", Matcher: "compact", Sub: "post-compact"},
	{Event: "Stop", Sub: "turn-end", Emit: "json"},
	// Inyección por turno. Sin ella, Codex recibía el protocolo una sola vez al
	// arrancar, en un archivo estático que compite con todo el contexto y se
	// diluye según crece la conversación — la diferencia observable entre "el
	// agente sigue el método" y "lo siguió al principio".
	// --agent codex (HCD-077): elige el bootstrap y la política del
	// recordatorio de plan propios de Codex. Migrarlo reescribe el comando y
	// Codex vuelve a pedir que se autorice.
	{Event: "UserPromptSubmit", Sub: "user-prompt-submit", Emit: "json", Agent: "codex"},
	// Captura pasiva de aprendizajes de subagentes (feature 030, US3,
	// capacidad C3). Añadida AL FINAL: codex_gomemory_hooks_test.go usa el
	// índice [2] para llegar a Stop, y añadir aquí no lo desplaza.
	//
	// ⚠ A diferencia del resto de esta tabla, esta entrada NO se verificó en
	// sesión interactiva — se basa en documentación oficial de Codex +
	// inspección de `strings` sobre el binario instalado (0.154.0, que
	// contiene "SubagentStop" y "last_assistant_message"). Confirmar en vivo
	// antes de darla por tan sólida como el resto (specs/030-auto-compact-context/
	// quickstart.md, Q0). Emit=json: SubagentStop exige salida JSON válida
	// aunque no haya nada que inyectar al modelo.
	{Event: "SubagentStop", Sub: "subagent-stop", Emit: "json"},
	// mem expand (feature 040). Añadidas AL FINAL por el mismo motivo que
	// SubagentStop. SessionStart, UserPromptSubmit y Stop son eventos que esta
	// tabla ya verificó en sesión interactiva; si bloquean en prompt y stop se
	// verifica de extremo a extremo en T032.
	{Event: "SessionStart", Matcher: "startup|resume|clear|compact", Sub: "expand session-start", Emit: "json"},
	{Event: "UserPromptSubmit", Sub: "expand prompt", Emit: "json"},
	// PreToolUse y PostToolUse verificados en sesión interactiva real con
	// codex-cli 0.163.0 el 2026-10-21 (specs/040-expand-supertools/evidence/
	// codex-probe.md): disparan con Bash, apply_patch y
	// collaborationspawn_agent, y la respuesta hookSpecificOutput con
	// permissionDecision "deny" bloquea Bash y apply_patch.
	{Event: "PreToolUse", Matcher: "Bash|apply_patch|collaborationspawn_agent", Sub: "expand pre-tool", Emit: "json"},
	{Event: "PostToolUse", Matcher: "Bash", Sub: "expand post-tool", Emit: "json"},
	{Event: "Stop", Sub: "expand stop", Emit: "json"},
}

// CodexGomemoryHooks expone la tabla para quien tenga que escribirla. Vive en
// este paquete —el dueño de los artefactos de cada agente— y no en el
// instalador, para que el diagnóstico y la instalación lean la MISMA
// declaración: un hook que se instala y no se observa es el punto ciego que
// esta feature cierra.
func CodexGomemoryHooks() []CodexHook { return codexGomemoryHooks }

// CodexToolOutputHook es el hook de salidas de herramientas que la feature 033
// llegó a registrar. Codex rechaza siempre updatedMCPToolOutput («PostToolUse
// hook returned unsupported updatedMCPToolOutput»), así que ya no se instala:
// la declaración solo se conserva para que la instalación lo retire.
var CodexToolOutputHook = CodexHook{Event: "PostToolUse", Sub: "tool-output codex"}

// CodexConfigPath usa la misma raíz que el host para leer la configuración.
func CodexConfigPath() (string, error) {
	if dir := os.Getenv("CODEX_HOME"); dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", err
		}
		// Codex canonicaliza CODEX_HOME antes de formar las claves de hooks/list.
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = real
		}
		return filepath.Join(abs, "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "config.toml"), nil
}

// No exponer rutas privadas en los informes de doctor.
func codexConfigLabel() string {
	if os.Getenv("CODEX_HOME") != "" {
		return "$CODEX_HOME/config.toml"
	}
	return "~/.codex/config.toml"
}

// CodexGlobalRegistrationExists reporta si config.toml registra el servidor
// gomemory bajo [mcp_servers.gomemory].
func CodexGlobalRegistrationExists() bool {
	doc, err := readCodexConfig()
	if err != nil {
		return false
	}
	servers, _ := doc["mcp_servers"].(map[string]any)
	_, existe := servers["gomemory"]
	return existe
}

// SostieneEntradaDePlan reconoce, dentro de la tabla, el hook por el que viaja
// la entrada al modo plan de Codex.
//
// El agente no expone un evento de cambio de modo —por eso no sostiene el nivel
// 1—, así que el nivel 2 lo sostiene la inyección por turno de UserPromptSubmit
// (verificado en sesión interactiva, Codex 0.151.0). Se declara aquí, junto a
// la tabla, para que el diagnóstico compruebe EL MISMO artefacto que el
// instalador escribe: mientras esta correspondencia vivió solo en un comentario,
// el inspector no supo qué mirar y reportó el canal como desconocido.
// Solo el de inyección por turno: `expand prompt` (feature 040) también va en
// UserPromptSubmit, pero no sostiene la entrada al modo plan.
func (h CodexHook) SostieneEntradaDePlan() bool {
	return h.Event == "UserPromptSubmit" && h.Sub == "user-prompt-submit"
}

// CodexPlanEntryHook devuelve el hook que sostiene la entrada al modo plan.
// ok=false significa que la tabla dejó de declararlo: el diagnóstico lo reporta
// como canal roto antes que afirmar una capacidad que nadie comprobó.
func CodexPlanEntryHook() (CodexHook, bool) {
	for _, h := range codexGomemoryHooks {
		if h.SostieneEntradaDePlan() {
			return h, true
		}
	}
	return CodexHook{}, false
}

// CodexHookInstalado reporta si config.toml tiene enganchado ese hook concreto.
func CodexHookInstalado(h CodexHook) bool {
	doc, err := readCodexConfig()
	if err != nil {
		return false
	}
	hooks, _ := doc["hooks"].(map[string]any)
	return CodexHookPresente(hooks, h)
}

// CodexMissingGomemoryHooks devuelve los subcomandos de gomemory que NO están
// enganchados en config.toml. Lista vacía = el ciclo está completo.
func CodexMissingGomemoryHooks() []string { return codexMissingHooks(nil) }

// CodexMissingLifecycleHooks restringe el diagnóstico al ciclo de sesión.
//
// Deja fuera el hook de entrada al modo plan porque ese artefacto tiene canal
// propio (plan_entry): contarlo en ambos haría que una sola ausencia se
// reportara dos veces, con dos remedios, como si fueran dos faltas.
func CodexMissingLifecycleHooks() []string {
	return codexMissingHooks(func(h CodexHook) bool { return !h.SostieneEntradaDePlan() })
}

// CodexLifecycleHookSubs enumera los subcomandos del ciclo de sesión. Existe
// para que el informe describa lo que la tabla declara HOY: la enumeración
// escrita a mano en el detalle del canal ya se había quedado corta al añadirse
// un hook, y una lista que miente no avisa de nada.
func CodexLifecycleHookSubs() []string {
	return codexHookSubs(func(h CodexHook) bool { return !h.SostieneEntradaDePlan() })
}

// codexMissingHooks recorre la tabla —filtrada por incluir, nil = todos— y
// devuelve los subcomandos ausentes de config.toml.
func codexMissingHooks(incluir func(CodexHook) bool) []string {
	doc, err := readCodexConfig()
	if err != nil {
		// Sin config legible no se puede afirmar que los hooks estén: se
		// reportan todos como faltantes antes que declarar un ciclo sano que
		// nadie comprobó.
		return codexHookSubs(incluir)
	}
	hooks, _ := doc["hooks"].(map[string]any)
	var faltan []string
	for _, h := range codexGomemoryHooks {
		if incluir != nil && !incluir(h) {
			continue
		}
		if !CodexHookPresente(hooks, h) {
			faltan = append(faltan, h.Sub)
		}
	}
	return faltan
}

func codexHookSubs(incluir func(CodexHook) bool) []string {
	out := make([]string, 0, len(codexGomemoryHooks))
	for _, h := range codexGomemoryHooks {
		if incluir != nil && !incluir(h) {
			continue
		}
		out = append(out, h.Sub)
	}
	return out
}

// CodexHookGroup arma el grupo TOML que Codex espera para un enganche.
// CodexHookCommand es la forma canónica del comando de un hook: el subcomando y,
// solo si la tabla lo declara, el dialecto de salida.
//
// Vive aparte porque tiene DOS consumidores —el que instala un hook nuevo y el
// que reconcilia uno ya instalado— y tenerla escrita dos veces era justo lo que
// permitía que divergieran: una sabía añadir el --emit y la otra no sabía
// retirarlo.
func CodexHookCommand(h CodexHook, memCommand string) string {
	comando := fmt.Sprintf("%s hook %s", memCommand, h.Sub)
	if h.Emit != "" {
		comando += " --emit=" + h.Emit
	}
	if h.Agent != "" {
		comando += " --agent " + h.Agent
	}
	return comando
}

func CodexHookGroup(h CodexHook, memCommand string) map[string]any {
	group := map[string]any{
		"hooks": []any{map[string]any{
			"type":    "command",
			"command": CodexHookCommand(h, memCommand),
		}},
	}
	if h.Matcher != "" {
		group["matcher"] = h.Matcher
	}
	return group
}

// CodexHookPresente reconoce un hook de gomemory por el subcomando y el
// dialecto de salida que invoca, no por la ruta del binario: quien instaló con
// `mem` y quien lo hizo con una ruta absoluta tienen el mismo ciclo enganchado,
// y reinstalar no debe duplicarlo. El dialecto también es parte del contrato:
// un hook que inyecta texto sin --emit=text sigue siendo una instalación
// incompleta aunque el subcomando coincida.
func CodexHookPresente(hooks map[string]any, h CodexHook) bool {
	return codexHookMatches(hooks, h, func(int, int) bool { return true })
}

// Codex identifica cada acción por sus índices originales, incluidos los
// grupos de otros proveedores. No filtrar ni reordenar antes de enumerar.
func codexHookMatches(hooks map[string]any, h CodexHook, accept func(group, action int) bool) bool {
	grupos, _ := hooks[h.Event].([]any)
	for i, g := range grupos {
		grupo, ok := g.(map[string]any)
		if !ok {
			continue
		}
		matcher, _ := grupo["matcher"].(string)
		if matcher != h.Matcher {
			continue
		}
		acciones, _ := grupo["hooks"].([]any)
		for j, a := range acciones {
			accion, ok := a.(map[string]any)
			if !ok {
				continue
			}
			cmd, _ := accion["command"].(string)
			if GomemoryHookIndex(cmd, h.Sub) < 0 {
				continue
			}
			if h.Agent != "" && !codexHookAgent(cmd, h.Agent) {
				continue
			}
			validEmit := h.Emit == "" && !strings.Contains(cmd, "--emit") ||
				h.Emit != "" && codexHookEmits(cmd, h.Emit)
			if validEmit && accept(i, j) {
				return true
			}
		}
	}
	return false
}

// codexHookAgent reporta si el comando declara --agent <agent>, en cualquiera
// de las dos formas que acepta el hook (hookAgentFlag): `--agent codex` o
// `--agent=codex` (HCD-077).
func codexHookAgent(command, agent string) bool {
	padded := " " + command + " "
	return strings.Contains(padded, " --agent "+agent+" ") || strings.Contains(padded, " --agent="+agent+" ")
}

func codexHookEmits(command, emit string) bool {
	fields := strings.Fields(command)
	for i, field := range fields {
		if field == "--emit="+emit || field == "--emit" && i+1 < len(fields) && fields[i+1] == emit {
			return true
		}
	}
	return false
}

func readCodexConfig() (map[string]any, error) {
	path, err := CodexConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc := map[string]any{}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return doc, nil
}
