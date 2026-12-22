# Declarar en agy el canal al agente del turno siguiente con evidencia de 1.6.1

ID: HCD-129
Tipo: evolution
Carril: fast
Motivo: Cambio acotado del registro de capacidades con evidencia observada; sin decisiones interdependientes

## Intención
Que mem doctor declare agent_turn_channel de agy como soportado solo con evidencia de punta a punta en agy 1.6.1 (aviso pendiente de turn-end entregado por injectSteps en el PreInvocation del turno siguiente) y que los motivos restantes citen la versión observada


## Alcance
Incluido: en `domain/agents.go`, entrada `agy` de `KnownAgents`, pasar `CompactionAgentTurnChannel` de `CompactionUnavailable` a `Compaction` (true), con un comentario que cite la evidencia; precisar el motivo de `CompactionHumanChannel` con lo observado en agy 1.6.1 en modo `-p`; ampliar `tests/contract/hcd015_agy_capabilities_test.go` para fijar ambas cosas; registrar la sonda en `docs/evidence/hcd129/agy-1.6.1.md`; una observación de punta a punta con agy 1.6.1 real y el binario con HCD-130 (sin `GOMEMORY_CONVERSATION_ID`).
Excluido: declarar `CompactionHumanChannel` (falta la prueba en sesión interactiva); reverificar en 1.6.1 los motivos de compactación, resumen y subagente, que siguen citando la versión donde se observaron (1.4.12); cambios en hooks, instalador o `printDoctorCompaction`; la corrección de `turn-end` (HCD-130, cerrada).

## ¿Qué pasa si no lo hacemos?
`mem doctor` sigue diciendo que en agy «no se comprobó» el canal hacia el agente, cuando ya está comprobado y funciona: el aviso que deja `Stop` llega al turno siguiente como `SYSTEM_MESSAGE` por `injectSteps` de `PreInvocation`. La matriz de capacidades queda desfasada respecto del cliente y de HCD-130, y nada fija con una prueba que agy usa ese canal.

## Alternativa más barata
Dejar solo el documento de evidencia sin tocar `KnownAgents`. Es más barato pero `mem doctor` seguiría mostrando el motivo obsoleto, que es justo lo que pidió la persona. El cambio en código es de dos líneas y una aserción.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. `domain/agents.go`: agy declara `CompactionAgentTurnChannel` y el motivo de `CompactionHumanChannel` cita 1.6.1 → `go test ./tests/contract/ -run 'TestHCD015AgyCapabilities|TestCompaction' -count=1` (rojo antes del cambio)
- [x] 2. Sin regresiones en doctor y capacidades → `go test ./domain/ ./adapters/primary/cli/ -run 'Compaction|Doctor|Agy|HCD130' -count=1`
- [x] 3. `docs/evidence/hcd129/agy-1.6.1.md`: punta a punta en agy real (1.6.2, actualizado solo tras la sonda en 1.6.1) con el binario de HCD-130, sin `GOMEMORY_CONVERSATION_ID`: `Stop` deja el aviso y el turno siguiente lo recibe como `SYSTEM_MESSAGE` → observación manual (agy real, no automatizable en CI; sin rojo)

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 05:25 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCD015AgyCapabilities|TestCompaction' -count=1` (salida 1)
      --- FAIL: TestHCD015AgyCapabilities (0.00s)
          hcd015_agy_capabilities_test.go:37: agy debe declarar el canal hacia el agente en el turno siguiente
          hcd015_agy_capabilities_test.go:40: una capacidad soportada no lleva motivo de indisponibilidad
          hcd015_agy_capabilities_test.go:43: el motivo del canal hacia la persona debe citar la versión observada
      FAIL
      FAIL	mem/tests/contract	0.558s
      FAIL
- 2026-12-22 05:25 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCD015AgyCapabilities|TestCompaction' -count=1` (salida 1)
      --- FAIL: TestHCD015AgyCapabilities (0.00s)
          hcd015_agy_capabilities_test.go:37: agy debe declarar el canal hacia el agente en el turno siguiente
          hcd015_agy_capabilities_test.go:40: una capacidad soportada no lleva motivo de indisponibilidad
          hcd015_agy_capabilities_test.go:43: el motivo del canal hacia la persona debe citar la versión observada
      FAIL
      FAIL	mem/tests/contract	0.374s
      FAIL
- 2026-12-22 05:25 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCD015AgyCapabilities|TestCompaction' -count=1` (salida 1)
      --- FAIL: TestHCD015AgyCapabilities (0.00s)
          hcd015_agy_capabilities_test.go:37: agy debe declarar el canal hacia el agente en el turno siguiente
          hcd015_agy_capabilities_test.go:40: una capacidad soportada no lleva motivo de indisponibilidad
          hcd015_agy_capabilities_test.go:43: el motivo del canal hacia la persona debe citar la versión observada
      FAIL
      FAIL	mem/tests/contract	0.313s
      FAIL
- 2026-12-22 05:25 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract/ -run 'TestHCD015AgyCapabilities|TestCompaction' -count=1` (salida 0)
      ok  	mem/tests/contract	0.410s
- 2026-12-22 05:25 -05:00 · tarea 2 · verde · caducada · `go test ./domain/ ./adapters/primary/cli/ -run 'Compaction|Doctor|Agy|HCD130' -count=1` (salida 0)
      ok  	mem/domain	0.262s [no tests to run]
      ok  	mem/adapters/primary/cli	2.400s
- 2026-12-22 05:26 -05:00 · tarea 3 · manual · caducada
      agy 1.6.2 real, binario con HCD-130 en PATH, sin GOMEMORY_CONVERSATION_ID: tras Stop del turno A existe .pending-agent-notice; en el turno B la cola se consume y el transcript muestra SYSTEM_MESSAGE (SYSTEM_SDK, paso 21) con 'AVISO DE MEMORIA' tras USER_INPUT; el modelo lo cita. Detalle en docs/evidence/hcd129/agy-1.6.1.md
- 2026-12-22 05:26 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract/ -run 'TestHCD015AgyCapabilities|TestCompaction' -count=1` (salida 0)
      ok  	mem/tests/contract	0.387s
- 2026-12-22 05:27 -05:00 · tarea 2 · verde · caducada · `go test ./domain/ ./adapters/primary/cli/ -run 'Compaction|Doctor|Agy|HCD130' -count=1` (salida 0)
      ok  	mem/domain	0.217s [no tests to run]
      ok  	mem/adapters/primary/cli	2.289s
- 2026-12-22 05:30 -05:00 · tarea 3 · manual · caducada
      Reobservado tras cambios ajenos (HCD-131): agy 1.6.2, binario recompilado del árbol actual en PATH, sin GOMEMORY_CONVERSATION_ID. Turno A: .pending-agent-notice escrito tras Stop. Turno B: cola consumida; transcript paso 28 USER_INPUT (sin el texto del aviso), paso 29 SYSTEM_MESSAGE SYSTEM_SDK con 'AVISO DE MEMORIA'; el modelo responde SI y lo cita.
- 2026-12-22 05:31 -05:00 · tarea 3 · manual · caducada
      Reobservado tras cambios ajenos (HCD-131): agy 1.6.2, binario recompilado del árbol actual en PATH, sin GOMEMORY_CONVERSATION_ID. Turno A: .pending-agent-notice escrito tras Stop. Turno B: cola consumida; transcript paso 28 USER_INPUT (sin el texto del aviso), paso 29 SYSTEM_MESSAGE SYSTEM_SDK con 'AVISO DE MEMORIA'; el modelo responde SI y lo cita.
- 2026-12-22 05:34 -05:00 · tarea 3 · manual · vigente
      Reobservado con árbol estable: agy 1.6.2, binario recompilado del árbol actual en PATH, sin GOMEMORY_CONVERSATION_ID. Turno A: .pending-agent-notice escrito tras Stop. Turno B: cola consumida; transcript paso 36 USER_INPUT (sin el texto del aviso), paso 37 SYSTEM_MESSAGE SYSTEM_SDK con 'AVISO DE MEMORIA'; el modelo responde SI y lo cita.
- 2026-12-22 05:34 -05:00 · tarea 2 · verde · vigente · `go test ./domain/ ./adapters/primary/cli/ -run 'Compaction|Doctor|Agy|HCD130' -count=1` (salida 0)
      ok  	mem/domain	0.218s [no tests to run]
      ok  	mem/adapters/primary/cli	4.922s

## Fusión
work_revision: 2b6b238500b4
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: omitida: Vía rápida sin señales (domain/agents.go 257 líneas, +8 líneas de producción, `impact --cycles` 0 ciclos con cobertura complete).

## Siguiente
Cerrada con aprobación sobre la revisión 2b6b238500b4.
