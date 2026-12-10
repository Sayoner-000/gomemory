# HCD-100: sonda de agy 1.5.28

Fecha: 2026-12-10. `agy` 1.5.28 (`agy --version`), `mem` compilado desde `main` con HCD-099, `-p` con `--print-timeout 240s` y `--effort low`. Completa lo que [HCD-088](../hcd088/agy-1.5.25.md) dejó sin observar en la serie 1.5.

## Método

El mismo de [HCD-015](../hcd015/agy-native.md): proyecto temporal `/tmp/hcd100-agy/project` (git y `mem init`), `GOMEMORY_DATA_HOME` temporal y un grupo `hcd100-probe` en `.agents/hooks.json` del proyecto. Su script guarda la entrada de cada evento y responde:

- `PreInvocation`: `{"injectSteps":[{"ephemeralMessage":"HCD100_MARK_INV_<n>"}]}`.
- `PreToolUse`: `{"decision":"deny","reason":"HCD100_DENIED_BY_HOOK"}` si `CommandLine` contiene `HCD100_DENY`; en otro caso, ninguna salida.
- Resto de eventos: `{}`.

No se tocó `~/.gemini/config`: los hooks globales de la persona (`gomemory-lifecycle` y `agy-gomemory-flow`) se ejecutaron también, contra el almacén temporal. El prompt fue sintético: ejecutar `echo HCD100_OK`, ejecutar `echo HCD100_DENY`, crear `nota.txt` y leer `main.go`. No se capturaron credenciales ni historial. Conversación `a35a04fb-edc0-46aa-a3ce-83b95d35c1d8`.

## Eventos y campos

| Evento | Campos recibidos (además de `lastUserInput`) |
|---|---|
| `SessionStart` | `artifactDirectoryPath`, `conversationId`, `cwd`, `hookEventName`, `modelName`, `rootConversationId`, `transcriptPath`, `workspacePaths` |
| `PreInvocation` | los anteriores más `initialNumSteps` e `invocationNum` (0 y 1 en este turno) |
| `PreToolUse` | los comunes más `stepIdx` y `toolCall` |
| `PostToolUse` | los comunes más `stepIdx`, `toolCall`, `result` y `error` |
| `Stop` | los comunes más `continuationActive`, `error`, `executionNum`, `fullyIdle` y `terminationReason` |

`toolCall` trae los campos que usa `planAgyHookFor`:

| Herramienta | `toolCall.name` | `toolCall.args` |
|---|---|---|
| terminal | `run_command` | `CommandLine` (`echo HCD100_OK`), `toolSummary` |
| escritura | `write_file` | `Path` (`/tmp/hcd100-agy/project/nota.txt`) |
| lectura | `read_file` | `Path` (`/tmp/hcd100-agy/project/main.go`) |

En sesiones reales del mismo día (HCD-099, conversaciones `4f015b55` y `5eb8c2ae`) los valores de `args` llegaron también entre comillas (`"\"/ruta\""`); `cleanAgyArg` cubre ambas formas. `ask_question` dispara `PreToolUse` y `PostToolUse` con `toolCall.name = "ask_question"`.

## Respuesta a `decision`

- `{"decision":"deny","reason":"…"}`: el comando no se ejecutó y el modelo recibió `tool call denied by pre-tool hook: HCD100_DENIED_BY_HOOK`. Un comando denegado no dispara `PostToolUse`. Igual que en 1.4.12.
- Sin salida: la herramienta se ejecutó (`echo HCD100_OK`, `write_file`, `read_file`).
- `{}` sin `decision` **deniega** la herramienta, con motivo vacío (`tool call denied by pre-tool hook:`). Se observó en una primera pasada en la que el script respondía `{}` a todo `PreToolUse`: los cuatro pasos se denegaron. gomemory no responde `{}` en `PreToolUse`: `agyDefaultResponse` devuelve `{"decision":"allow"}`.
- `{"decision":"allow"}` de `mem hook agy PreToolUse` ejecutó `write_file` y `run_command` en `-p` con `"toolPermission": "always-proceed"` en `settings.json` (HCD-099, conversación `4f015b55`). HCD-015 vio que en 1.4.12 `allow` no bastaba en `-p` sin ese ajuste; no se repitió aquí.

## `injectSteps` llega a la conversación

`transcript_full.jsonl` y `transcript.jsonl` de la conversación contienen `HCD100_MARK_INV_0` y `HCD100_MARK_INV_1` como pasos `SYSTEM_MESSAGE`, y también el texto que inyectó `mem hook agy PreInvocation` (`Antes de responder, llama a get_context (servidor MCP gomemory)…`).

## Modo plan

El payload no trae ningún campo de modo, ni con `agy --mode plan` (HCD-099, conversación `4f015b55`). `lastUserInput` llega con el texto del prompt tal cual, incluido `/plan …` y `[Approved] implementation_plan.md`.

## Conclusión

El contrato que usa gomemory (`conversationId`, `workspacePaths`, `lastUserInput`, `invocationNum`, `fullyIdle`, `transcriptPath`, `toolCall.name`, `toolCall.args.CommandLine`, `toolCall.args.Path`, `decision` con `deny` y `reason`, e `injectSteps` con `ephemeralMessage`) se mantiene en 1.5.28. La serie `1.5` se añade a `agyVerifiedSeries` con esta evidencia. Cambio a tener en cuenta en sondas futuras: un `{}` en `PreToolUse` deniega; para no decidir, no hay que escribir nada.
