# HCD-118: sonda de agy 1.6.0

Fecha: 2026-12-19. `agy` 1.6.0 (`agy --version`), `mem` 2.74.4, `--print-timeout 240s --effort low -p "<prompt>"`, modelo `gemini-4-neon-low`. Completa para la serie 1.6 lo que [HCD-100](../hcd100/agy-1.5.28.md) observó en 1.5.28.

## Método

El mismo de [HCD-015](../hcd015/agy-native.md) y HCD-100: proyecto temporal `/tmp/hcd118-agy/project` (git y `mem init`), `GOMEMORY_DATA_HOME` temporal y un grupo `hcd118-probe` en `.agents/hooks.json` del proyecto. Su script guarda la entrada de cada evento y responde:

- `PreInvocation`: `{"injectSteps":[{"ephemeralMessage":"HCD118_MARK_INV_<n>"}]}`.
- `PreToolUse`: `{"decision":"deny","reason":"HCD118_DENIED_BY_HOOK"}` si `toolCall.args.CommandLine` contiene `HCD118_DENY`; en otro caso, ninguna salida.
- Resto de eventos: `{}`.

No se tocó `~/.gemini/config`: los hooks globales de la persona (`gomemory-lifecycle` y `agy-gomemory-flow`) se ejecutaron también, contra el almacén temporal. El prompt fue sintético: ejecutar `echo HCD118_OK`, ejecutar `echo HCD118_DENY`, crear `nota.txt` y leer `main.go`. No se capturaron credenciales ni historial. Conversación `7d0b80f6-74f5-4ad5-96a5-872acb031f61`.

Tropiezos de la sonda, sin efecto en el contrato que usa gomemory:

- `agy -p --print-timeout 240s "<prompt>"` falla en 1.6.0: `-p` toma su valor como prompt (`-p took "--print-timeout" as its prompt`). El prompt va pegado al flag y las demás opciones, antes.
- En `.agents/hooks.json`, `SessionStart`, `PreInvocation` y `Stop` van en formato plano (`[{"type":"command","command":…}]`), como los escribe `InstallAgyGlobal`. Con la envoltura `{"hooks":[…]}` de los eventos con matcher, `agy -p "/hooks"` los lista sin comando y no se ejecutan.
- Una primera pasada filtraba `HCD118_DENY` en todo el stdin; como `lastUserInput` lo contiene, se denegaron las cuatro herramientas. El filtro definitivo mira solo `CommandLine`.

## Eventos y campos

| Evento | Campos recibidos |
|---|---|
| `SessionStart` | `artifactDirectoryPath`, `conversationId`, `cwd`, `hookEventName`, `lastUserInput`, `modelName`, `rootConversationId`, `transcriptPath`, `workspacePaths` |
| `PreInvocation` | los anteriores más `initialNumSteps` e `invocationNum` (de 0 a 4 en este turno) |
| `PreToolUse` | los comunes más `stepIdx` y `toolCall` |
| `PostToolUse` | los comunes más `stepIdx`, `toolCall`, `result` y `error` |
| `Stop` | los comunes más `continuationActive`, `error`, `executionNum`, `fullyIdle` (`true`) y `terminationReason` (`NO_TOOL_CALL`) |

`workspacePaths` llegó como `["/tmp/hcd118-agy/project"]`. `toolCall` trae los campos que usa `planAgyHookFor`, más `id`, que no figuraba en la evidencia de 1.5.28:

| Herramienta | `toolCall.name` | `toolCall.args` |
|---|---|---|
| terminal | `run_command` | `CommandLine` (`echo HCD118_OK`), `WaitMsBeforeAsync`, `toolSummary` |
| escritura | `write_file` | `Path` (`/tmp/hcd118-agy/project/nota.txt`), `Content`, `Overwrite` |
| lectura | `read_file` | `Path` (`/tmp/hcd118-agy/project/main.go`) |

En esta sesión los valores de `args` llegaron sin comillas extra; `cleanAgyArg` sigue cubriendo ambas formas.

## Respuesta a `decision`

- `{"decision":"deny","reason":"…"}`: `echo HCD118_DENY` no se ejecutó y el transcript recoge `tool call denied by pre-tool hook: HCD118_DENIED_BY_HOOK`. Un comando denegado no dispara `PostToolUse`: hubo 4 `PreToolUse` y 3 `PostToolUse`. Igual que en 1.4.12 y 1.5.28.
- Sin salida del grupo de prueba y `{"decision":"allow"}` del grupo global de gomemory: `run_command`, `write_file` y `read_file` se ejecutaron (`nota.txt` creado, `result` en `PostToolUse`).
- No se repitió el caso `{}` en `PreToolUse` que en 1.5.28 denegaba. El changelog incluido en el binario dice que los `PreToolUse` de usuario y workspace pasan a fallar en abierto ante decisiones no reconocidas. gomemory no depende de ello: `agyDefaultResponse` devuelve `{"decision":"allow"}`.

## `injectSteps` llega a la conversación

`transcript_full.jsonl` de la conversación contiene `HCD118_MARK_INV_0` a `HCD118_MARK_INV_4` como pasos `SYSTEM_MESSAGE` y el texto que inyectó `mem hook agy PreInvocation` del grupo global (`Antes de responder, llama a get_context (servidor MCP gomemory)…`).

## `mem hook agy` con los payloads de 1.6.0

Con `GOMEMORY_DATA_HOME` temporal, los payloads guardados se pasaron a `mem hook agy <evento>` en el proyecto: `SessionStart` devolvió `injectSteps` con la memoria del proyecto, `PreInvocation` el `ephemeralMessage` del protocolo, `PreToolUse` `{"decision":"allow"}`, y `PostToolUse` y `Stop` `{}`.

## Conclusión

El contrato que usa gomemory (`conversationId`, `workspacePaths`, `lastUserInput`, `invocationNum`, `fullyIdle`, `transcriptPath`, `toolCall.name`, `toolCall.args.CommandLine`, `toolCall.args.Path`, `decision` con `deny` y `reason`, e `injectSteps` con `ephemeralMessage`) se mantiene en 1.6.0. La serie `1.6` se añade a `agyVerifiedSeries` con esta evidencia.
