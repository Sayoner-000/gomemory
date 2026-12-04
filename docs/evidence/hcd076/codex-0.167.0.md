# HCD-076 · Sonda del dialecto `codex-shell` en Codex 0.167.0

Fecha: 2026-12-03 · `codex-cli 0.167.0` · macOS.

## Montaje (aislado)

- `CODEX_HOME` temporal (`/tmp/hcd076-probe/codex-home`) con proveedor `probe` (`wire_api = "responses"`) apuntando a un servidor sintético en `127.0.0.1:18976`. Ninguna credencial real; `PROBE_API_KEY=x`.
- `approval_policy = "never"`, `sandbox_mode = "read-only"`, `features.hooks = true`.
- Hook `PostToolUse` con `matcher = '^Bash$'` que ejecuta `probe/hook.sh`: guarda el payload y responde `{"continue":false,"stopReason":"HCD076_REDUCED_SYNTHETIC"}`. La sonda prueba el contrato del host, no el binario `mem`.
- El servidor (`probe/server.py`) pide en el primer turno `exec_command` con `seq 1 3000 | sed s/^/HCD076_ORIGINAL_LINE_/` y registra cada petición.
- Confianza del hook: `--dangerously-bypass-hook-trust`, limitado a esta invocación y al hook propio de la sonda. La configuración habitual (`~/.codex`) no se tocó.

## Modalidades

| Modalidad | Cómo | `function_call_output` recibido por el proveedor |
|---|---|---|
| `codex exec` | `codex exec --dangerously-bypass-hook-trust --skip-git-repo-check` | `HCD076_REDUCED_SYNTHETIC` (24 caracteres), sin `HCD076_ORIGINAL` |
| Interactiva (TUI en PTY) | `probe/drive_tui.py --dangerously-bypass-hook-trust "ejecuta el comando"` | Petición 4 (turno principal, 13 herramientas): `HCD076_REDUCED_SYNTHETIC`, sin `HCD076_ORIGINAL` |
| `codex exec` sin confianza del hook | sin la opción anterior | original truncado por Codex (10 211 caracteres); el hook no se ejecuta |

En la ejecución interactiva hubo una petición auxiliar sin herramientas (n 2–3) a la que el servidor sintético respondió también con una llamada; Codex la devolvió como `unsupported call: exec_command`. Es un artefacto del servidor de prueba y no afecta al turno principal.

## Contrato observado del payload `PostToolUse`

`tool_name: "Bash"`, `tool_input.command` (cadena), `tool_response` (cadena), además de `session_id`, `turn_id`, `transcript_path`, `cwd`, `model`, `permission_mode` y `tool_use_id`. Coincide con lo que espera `rewriteToolOutput` para `codex-shell` (HCD-014, 0.166.0).

## Hallazgo adicional

Codex ya recorta por su cuenta la salida de `exec_command` (`max_output_tokens`, 10 000 tokens por defecto): el `tool_response` que recibe el hook empieza por `Warning: truncated output (original token count: 19224)`. La compresión de gomemory actúa sobre ese texto ya recortado, así que su ahorro máximo por llamada está acotado por ese tope.

## Conclusión

La sustitución con `continue:false` y `stopReason` funciona en Codex 0.167.0 en `exec` y en la TUI, con el mismo contrato que en 0.166.0. Requiere que el hook esté confiado (en uso normal, revisado desde la UI de Codex). Se puede admitir `codex-cli 0.167.0` en `CodexShellFeedbackVersionSupported` (tarea 4).

Huellas SHA-256: `hook-payload.json` `a666e288…57d4a7`; `requests.ndjson` `14b19c37…c3790` (en `/tmp/hcd076-probe`, no versionados por contener la salida sintética completa).
