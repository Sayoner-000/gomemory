package setup

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// CodexShellFeedbackHook usa el borde observado en HCD-014, separado del
// antiguo dialecto MCP. El ajuste del proyecto se comprueba en cada ejecución.
var CodexShellFeedbackHook = CodexHook{Event: "PostToolUse", Matcher: "^Bash$", Sub: "tool-output codex-shell"}

// codexShellFeedbackVersions son las versiones cuyo contrato se observó:
// 0.166.0 en HCD-014 y 0.167.0 en HCD-076 (docs/evidence/hcd076/codex-0.167.0.md).
var codexShellFeedbackVersions = map[string]bool{
	"codex-cli 0.166.0": true,
	"codex-cli 0.167.0": true,
}

// CodexShellFeedbackVersionSupported no extrapola la sonda de una versión a
// otras. Ampliar esta lista requiere comprobar el contrato del host nuevo.
func CodexShellFeedbackVersionSupported(version string) bool {
	return codexShellFeedbackVersions[strings.TrimSpace(version)]
}

// CodexShellFeedbackSupported se usa tanto al registrar como al ejecutar el
// hook: una actualización del host no conserva una afirmación de compatibilidad
// que solo se comprobó en la versión anterior. No invoca al modelo ni la red.
func CodexShellFeedbackSupported() bool {
	return CodexShellFeedbackVersionSupported(CodexInstalledVersion())
}

// codexPlanSignalVersions son las versiones de Codex en las que el payload de
// UserPromptSubmit trae permission_mode "plan" solo en modo Plan (HCD-077). La
// sonda de 0.167.0 (docs/evidence/hcd077/codex-0.167.0.md) observó que
// permission_mode refleja la política de aprobación y no el modo de
// colaboración, así que la lista está vacía. Añadir una versión exige repetir
// la sonda en ella.
var codexPlanSignalVersions = map[string]bool{}

// CodexPlanSignalVersionSupported reporta si esa versión de Codex tiene la
// señal de entrada a plan verificada. No extrapola entre versiones.
func CodexPlanSignalVersionSupported(version string) bool {
	return codexPlanSignalVersions[strings.TrimSpace(version)]
}

// CodexPlanSignalAny reporta si hay alguna versión verificada: si no la hay,
// quien decide la rama no necesita consultar la versión instalada.
func CodexPlanSignalAny() bool { return len(codexPlanSignalVersions) > 0 }

// CodexInstalledVersion devuelve la salida de `codex --version` sin espacios, o
// "" si Codex no está instalado o no responde en 500 ms.
func CodexInstalledVersion() string {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "codex", "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
