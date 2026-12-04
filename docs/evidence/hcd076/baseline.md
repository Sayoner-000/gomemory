# HCD-076 · Línea base (antes del cambio)

Fecha: 2026-12-03 · `gomemory 2.62.2` (binario local construido desde el árbol con `rectify-red`) · `codex-cli 0.167.0`.

## Tarea 1 · Bloque de arranque de Codex

Proyecto temporal `git init` con un archivo, `HOME` temporal con copia de `~/.memory/settings.json` (`context_compression_level: max`). Payloads sintéticos con forma de Codex (`session_id`, `source: startup`, `cwd`).

| Hook | Caracteres de `additionalContext` |
|---|---:|
| `mem hook session-start` | 2 235 |
| `mem hook user-prompt-submit` | 3 455 |
| **Suma** | **5 690** (tope `HookInlineContextMaxChars` = 10 000) |

Hallazgos:

- Con memoria vacía la suma cabe en el tope. Es una cota inferior: en proyectos reales el documento de arranque es mayor. Referencia de solo lectura con `mem context` (mismo documento que construye el arranque, ya comprimido en `max`): `pi-gomemory` 23 060 caracteres y `gomemory` 11 545. Ambos superan el tope de 10 000, así que en Codex el arranque llega recortado por `FitHookOutput` y el resto solo se recupera con `get_context`.
- `user-prompt-submit` entrega en Codex la instrucción de arranque escrita para Claude Code («PRIMERA ACCIÓN — ejecuta este ToolSearch…», con nombres `mcp__gomemory__…` y `select:`), que Codex no puede ejecutar. Son 3 455 caracteres (61 % del total medido) sin efecto en ese host.

## Tarea 2 · Salida de Bash por `codex-shell`

Mismo proyecto y `HOME` temporales, `tool_output_compression: true` solo en `.memory/settings.json` del proyecto temporal (`mem hook tool-output --enabled` → `true`). Payloads sintéticos `PostToolUse` con `tool_name: Bash`.

| Muestra | Caracteres originales | `codex-shell` (Codex 0.167.0) | Referencia: dialecto `claude` con el mismo texto |
|---|---:|---:|---:|
| A · salida repetitiva tipo `go test -v` (400 casos) | 63 493 | 0 (sin salida: llega el original entero) | 0 (sin salida: el motor no omitió nada con referencia) |
| B · `git log -p -n 3 -- domain` del repositorio | 29 818 | 0 (sin salida: llega el original entero) | 27 977 con referencia recuperable (−6,2 %) |

Hallazgos:

- Con Codex 0.167.0 el dialecto `codex-shell` no emite nada por la guarda de versión: toda salida de Bash llega entera.
- La referencia del dialecto `claude` acota lo esperable con el motor actual: una reducción modesta en salidas heterogéneas y ninguna en la repetitiva de la muestra A. La tarea 12 debe medirse con estas mismas muestras; no se debe esperar un ahorro mayor que el del motor.
