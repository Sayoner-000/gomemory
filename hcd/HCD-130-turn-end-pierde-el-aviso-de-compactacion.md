# turn-end pierde el aviso de compactación si el host no enlazó la conversación

ID: HCD-130
Tipo: fix
Carril: fast
Motivo: Fix con reproducción clara y una sola causa; sin decisiones abiertas

## Intención
Que turn-end adopte el session_id del payload antes de leer la huella por conversación, para que el aviso pendiente se escriba aunque el proceso del host no tenga enlace

## Reproducción
`go test ./adapters/primary/cli/ -run TestHCD130 -count=1` falla hoy: con la huella sobre el umbral en la conversación `conv-agy` y un proceso de hook sin enlace de host, `turn-end --emit=agy` no deja `.pending-agent-notice`.

Observado en un caso real (agy 1.6.1, `-p`, mem 2.76.2, proyecto temporal): con `compact_threshold=1`, `compact_agent_notice=true` y `.footprint` sembrado en `conversations/<hash>/`, el `Stop` de un turno reanudado con `-r` no dejó el aviso. El mismo payload, con `GOMEMORY_CONVERSATION_ID=<id>`, sí lo dejó, y el turno siguiente lo recibió como `SYSTEM_MESSAGE` (memoria 2753).

Causa: `hookTurnEnd` (`adapters/primary/cli/hook_session.go`) llama a `computeCompactNudge` antes de `hc.readStdin()`, que es quien adopta el `session_id` (`adoptHookConversation`). Sin adoptar, `perConversationPath` resuelve otra conversación. El comentario que justifica ese orden («`recordActivityCheckpoint` consume stdin») está desfasado desde HCD-114: `hookContext` guarda stdin y `readStdin` puede llamarse varias veces.

## Alcance
Incluido: leer el payload (y adoptar su conversación) al inicio de `hookTurnEnd`; corregir el comentario desfasado; prueba de regresión `TestHCD130TurnEndAdoptaLaConversacionAntesDeLaHuella`.
Excluido: declarar `agent_turn_channel` de agy en `KnownAgents` (HCD-129); cambiar el lado lector (`user-prompt-submit` ya adopta antes de consumir la cola); cambios en hostbind o en cómo agy publica su enlace; otros hooks.

## ¿Qué pasa si no lo hacemos?
El aviso al agente de que la sesión se compactará pronto (feature 030, US4) no se escribe cuando el proceso del host no tiene enlace con la conversación: agy `-p` reanudado y, en general, cualquier host cuyo `Stop` llegue sin enlace. El agente no recibe la invitación a guardar antes de compactar y puede perder decisiones no guardadas. Además, no se puede declarar el canal en agy (HCD-129) con evidencia de punta a punta.

## Alternativa más barata
Exportar `GOMEMORY_CONVERSATION_ID` en el entorno de los hooks de agy. No sirve: agy no permite fijarlo por conversación desde su configuración de hooks, y el fallo también afecta a cualquier host sin enlace. Mover una línea en `hookTurnEnd` es más barato y general.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → re-ejecutar la reproducción

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 05:15 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli/ -run TestHCD130 -count=1` (salida 1)
      --- FAIL: TestHCD130TurnEndAdoptaLaConversacionAntesDeLaHuella (0.01s)
          hcd130_turn_end_conversation_test.go:54: turn-end no dejó el aviso pendiente en la conversación del hook: ok=false texto=""
      FAIL
      FAIL	mem/adapters/primary/cli	0.366s
      FAIL
- 2026-12-22 05:15 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli/ -run TestHCD130 -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.400s
- 2026-12-22 05:17 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli/ -run TestHCD130 -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.382s
- 2026-12-22 05:22 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli/ -run TestHCD130 -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.414s

## Fusión
work_revision: 027e6aa73719
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: omitida: Vía rápida sin señales (hook_session.go 439 líneas, +5 líneas de producción, `impact --cycles` 0 ciclos con cobertura complete).

## Siguiente
Cerrada con aprobación sobre la revisión 027e6aa73719.
