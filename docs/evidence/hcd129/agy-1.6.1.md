# HCD-129 — Canales de compactación en agy 1.6.1 y 1.6.2

Fecha: 2026-12-22 · macOS arm64 · mem 2.76.2 y binario del árbol con HCD-130.

## Montaje

El mismo de [HCD-118](../hcd118/agy-1.6.0.md): proyecto temporal `/tmp/hcdprobe-agy/project` (git y `mem init`), `GOMEMORY_DATA_HOME` temporal y un grupo `probe` en `.agents/hooks.json` del proyecto, en formato plano. Su script guarda la entrada de cada evento y responde según la variante. Los grupos globales `gomemory-lifecycle` y `agy-gomemory-flow` de `~/.gemini/config/hooks.json` siguen activos.

Invocación: `agy --effort low --print-timeout 180s -p "…" < /dev/null`; reanudación con `-r <conversationId>`. En 1.6.1 la forma pegada `-p"…"` falla con `flags provided but not defined`, y sin `< /dev/null` la ejecución no termina. Modelo: gemini-4-neon-low.

Transcript: `~/.gemini/antigravity-cli/brain/<cid>/.system_generated/logs/transcript_full.jsonl`.

## Sonda de respuestas (agy 1.6.1)

| Evento y respuesta | Resultado |
|---|---|
| `PostInvocation` → `{"injectSteps":[{"ephemeralMessage":"X"}]}` | `X` aparece como `SYSTEM_MESSAGE` tras el `PLANNER_RESPONSE` del turno 1 y antes del `USER_INPUT` del turno 2; el modelo lo cita en el turno 2. |
| `Stop` → `injectSteps` | Se ignora. |
| `Stop` o `PostInvocation` → `systemMessage` (plano o anidado) | No llega al transcript ni a stdout/stderr, tampoco con `--output-format stream-json`. |

## Canal hacia el agente (C4), de punta a punta

El camino de gomemory: `Stop` → `mem hook agy Stop` (`turn-end`) deja `.pending-agent-notice` en la carpeta de la conversación cuando la huella supera `compact_threshold`; en el turno siguiente `PreInvocation` → `user-prompt-submit` lo consume y lo devuelve en `injectSteps`.

Ajustes: `.memory/settings.json` = `{"compact_threshold":1,"compact_agent_notice":true}`; `.footprint` sembrado a `100000` en `conversations/<hash>/` de la conversación.

1. **agy 1.6.1 con mem 2.76.2.** `Stop` no dejó el aviso: `turn-end` leía la huella antes de adoptar el `session_id` del payload y, sin enlace del proceso host, miraba otra conversación. Con `GOMEMORY_CONVERSATION_ID=<cid>` sí lo dejó, y el turno reanudado lo recibió como `SYSTEM_MESSAGE` (`SYSTEM_SDK`) justo después del `USER_INPUT`. Corregido en HCD-130.
2. **agy 1.6.2 (actualizado solo) con el binario de HCD-130 primero en `PATH`, sin `GOMEMORY_CONVERSATION_ID`.**
   - Turno A (`-r <cid>`, «Responde solo: OK-A»): tras el `Stop` existe `.pending-agent-notice`.
   - Turno B (`-r <cid>`): la cola queda consumida; el transcript tiene `USER_INPUT` (paso 20) y a continuación `SYSTEM_MESSAGE` con `source: SYSTEM_SDK` (paso 21) que contiene «AVISO DE MEMORIA: esta sesión ya acumuló bastante…»; el modelo responde «SI» y lo cita.

Conclusión: agy entrega el canal hacia el agente en el turno siguiente. `domain.KnownAgents` declara `CompactionAgentTurnChannel` para agy.

## Canal hacia la persona (C6)

No comprobado. En modo `-p` (1.6.1), `systemMessage` no se muestra. Falta observarlo en una sesión interactiva; hasta entonces sigue en `CompactionUnavailable` con ese motivo.

## Sin reverificar

Los motivos de evento de compactación, resumen compactado y texto final del subagente siguen citando agy 1.4.12, donde se observaron (HCD-015).
