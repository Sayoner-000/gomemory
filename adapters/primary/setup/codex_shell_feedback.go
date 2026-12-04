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
