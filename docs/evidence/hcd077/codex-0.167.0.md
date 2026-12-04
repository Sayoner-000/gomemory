# HCD-077 · Sonda de `permission_mode` en Codex 0.167.0

Fecha: 2026-12-04 · `codex-cli 0.167.0` · `gomemory 2.63.0` como servidor MCP · macOS.

## Montaje (aislado)

Arnés en `docs/evidence/hcd077/probe/` (`setup.sh`, `server.py`, `capture.sh`, `drive_tui.py`, `selftest.sh`):

- Directorio `/tmp/hcd077-probe` con `CODEX_HOME` propio (`codex-home/`), `HOME` propio para el servidor MCP de gomemory (`home/`) y un proyecto temporal con Git (`work/`). Octopus está activo en `work/.memory/settings.json`.
- El proveedor `probe` (`wire_api = "responses"`) apunta a un servidor sintético en `127.0.0.1:18977`. No usa credenciales reales (`PROBE_API_KEY=x`).
- `[mcp_servers.gomemory]` lanza el `mem` instalado con `env = { HOME = "/tmp/hcd077-probe/home" }`. `get_context` y `octopus_route_task` tienen `approval_mode = "approve"`, porque con `approval_policy = "never"` Codex rechaza las llamadas MCP que requieren aprobación («MCP tool call requires approval, but approval policy is never»).
- Hook `UserPromptSubmit` → `probe/capture.sh`: guarda el payload en `payloads.ndjson` y responde `{}`.
- Confianza del hook: `--dangerously-bypass-hook-trust`, solo en estas invocaciones.
- El servidor sintético registra en cada petición si Codex comunica al modelo el modo Plan (`"# Plan Mode"` en la petición, campo `collaboration_plan`).
- El modo Plan se activa en la TUI con el comando `/plan` antes del prompt (`drive_tui.py --keys '/plan\r'`).

## Resultado: `permission_mode` frente al modo de colaboración

| Modalidad | `approval_policy` | Modo (pedido) | Modo comunicado al modelo (`collaboration_plan`) | `permission_mode` en `UserPromptSubmit` |
|---|---|---|---|---|
| `codex exec` | `never` | Default | no registrado | `bypassPermissions` |
| TUI | `never` | Default | `false` | `bypassPermissions` |
| TUI | `never` | Plan (`/plan`) | `true` | `bypassPermissions` |
| TUI | `on-request` | Default | `false` | `default` |
| TUI | `on-request` | Plan (`/plan`) | `true` | `default` |

En modo Plan, Codex sí envía al modelo las instrucciones de Plan Mode. El hook, en cambio, recibe el mismo `permission_mode` que en Default con la misma política. En Codex 0.167.0, `permission_mode` refleja la política de aprobación, no el modo de colaboración. Nunca vale `"plan"` en estas cuatro combinaciones.

El payload de `UserPromptSubmit` trae `session_id`, `turn_id`, `transcript_path`, `cwd`, `hook_event_name`, `model`, `permission_mode` y `prompt`. No trae ningún campo de versión de Codex ni del modo de colaboración. No se encontró una fuente de versión ligada al proceso en el payload.

## Llamadas MCP de gomemory

Codex 0.167.0 agrupa las herramientas de un servidor MCP en una herramienta de tipo `namespace` llamada `mcp__gomemory`, con las herramientas dentro (`get_context`, `get_plan_context`, `octopus_route_task`…). El proveedor sintético emite la llamada con `namespace: "mcp__gomemory"` y `name: <herramienta>`:

- `mcp__gomemory__get_context`: `mcp: gomemory/get_context (completed)`. El `function_call_output` empieza por «Memoria persistente activa (gomemory)…».
- `mcp__gomemory__octopus_route_task` con `{"objective":"sonda HCD-077"}`: `mcp: gomemory/octopus_route_task (completed)`. La salida empieza por «T001 → INLINE…». El rollout registra `McpToolCall` con `server: "gomemory"` y `tool: "octopus_route_task"`.

Esto demuestra que Codex resuelve y ejecuta esos nombres. No demuestra que el modelo obedezca el texto de la regla: la llamada la decide el proveedor sintético.

## Aislamiento

`find ~/.memory ~/.codex -newer /tmp/hcd077-probe/start.marker -type f` solo listó `~/.codex/logs_2.sqlite-wal`. Ese archivo lo escribe la app de escritorio de Codex, que estaba abierta durante la sonda con su propio `app-server` sobre `~/.codex`. La sonda usa `CODEX_HOME=/tmp/hcd077-probe/codex-home` y no escribe ahí. En `~/.memory` no cambió nada. Los datos de la sonda quedaron en `/tmp/hcd077-probe`; no se versionan.

## Conclusión (regla de decisión del alcance)

Hay señal solo si `permission_mode` vale `"plan"` en modo Plan con las dos políticas y otro valor en Default. En Codex 0.167.0 no vale `"plan"` en ninguna combinación. Resultado: **sin señal**. La lista de versiones de Codex con señal de plan queda **vacía** (tarea 7), y Codex usa la rama sin señal (palabras clave, Q4) con `permission_mode` ignorado para Codex.
