# HCD-088: sonda de agy 1.5.25 (incompleta)

Fecha: 2026-12-07. `agy` 1.5.25, `mem` 2.66.4, `-p` con `--print-timeout 240s`. Proyecto y `GOMEMORY_DATA_HOME` temporales bajo `/private/tmp/hcd088-agy`, con una memoria sintética (`HCD088_MEMORIA_REAL`). Siguiendo el método de [HCD-015](../hcd015/agy-native.md), `.agents/hooks.json` del proyecto registra un grupo cuyo script guarda la entrada y la salida de `mem hook agy <evento>`. En `PreToolUse`, el script cambia `allow` por `auto_approve`, porque `allow` no ejecuta en `-p`. No se capturaron credenciales ni historial; el prompt fue sintético.

## Resultado

La sesión terminó antes de llamar al modelo. agy respondió:

```
AGY_ERROR: {"short_error":"PERMISSION_DENIED (code 403): This service has been disabled in this account for violation of Terms of Service. Please submit an appeal to continue using this product.","status":"PERMISSION_DENIED","error_code":403, ...}
```

Es un bloqueo de la cuenta de Antigravity de la persona, ajeno a gomemory. No se intentó sortearlo.

Nota de uso: `--print-timeout` tiene que ir antes de `-p`; si va después, `-p` toma el flag como prompt y agy sale con código 2.

## Lo que se observó antes del fallo

| Evento | Campos recibidos | Salida de `mem hook agy` |
|---|---|---|
| `SessionStart` | `artifactDirectoryPath`, `conversationId`, `cwd`, `hookEventName`, `lastUserInput`, `modelName`, `rootConversationId`, `transcriptPath`, `workspacePaths` | `injectSteps` |
| `PreInvocation` | los anteriores más `initialNumSteps` e `invocationNum` | `injectSteps` |
| `Stop` | los comunes más `continuationActive`, `error`, `executionNum`, `fullyIdle` y `terminationReason` | `{}` |

- Siguen llegando todos los campos que usa `planAgyHookFor` en estos tres eventos: `conversationId`, `workspacePaths`, `lastUserInput`, `invocationNum`, `fullyIdle` y `transcriptPath`.
- Son nuevos frente a 1.4.12: `cwd`, `hookEventName`, `rootConversationId` y, en `Stop`, `continuationActive`. gomemory los ignora, así que no rompen nada.

## Lo que falta para declarar compatible la serie 1.5

- `PreToolUse` y `PostToolUse`: los campos `toolCall.name`, `toolCall.args.CommandLine` y `toolCall.args.Path`, y la respuesta a `decision`. De ellos dependen las reglas de expand y la observación de comandos.
- Que lo que se inyecta con `injectSteps` llegue de verdad a la conversación (en 1.4.12 se comprobó en `transcript_full.jsonl`).

Completado en HCD-100 con agy 1.5.28: [agy-1.5.28.md](../hcd100/agy-1.5.28.md). Lo que sigue describe el estado al cerrar HCD-088.

Hasta completarlos, `mem doctor` mantiene agy 1.5.x como «sin comprobar», sin corrección automática (HCD-088, Q1). Para añadir la serie hay que repetir esta sonda con una cuenta activa y sumar `1.5` a `agyVerifiedSeries` en `adapters/primary/setup/agy_setup.go`, con la ruta de esta evidencia.
