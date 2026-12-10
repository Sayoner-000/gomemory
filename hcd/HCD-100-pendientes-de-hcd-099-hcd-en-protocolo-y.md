# Pendientes de HCD-099: HCD en protocolo y plan, telemetría plan_entry por agente y serie agy 1.5 comprobada

ID: HCD-100
Tipo: fix
Carril: fast
Motivo: Fix acotado con reproducción en código y sonda; tres cambios independientes sin decisiones interdependientes

## Intención
Que todos los agentes reciban la propuesta de HCD antes de implementar (protocolo y método de plan), que la entrada a plan se registre con el agente real y que agy 1.5 quede como serie comprobada con evidencia de sesión real

## Reproducción
Pendientes que dejó HCD-099 (memorias 2549, 2551, 2561):

1. C: `infrastructure/templates/locales/{es,en}/get_context.md.tmpl`, el respaldo `memoryProtocolReminder` de `adapters/primary/cli/cmd_hook.go` y el método de plan (`infrastructure/templates/atomic-plan-method.md`, `infrastructure/templates/locales/{es,en}/atomic_plan.md.tmpl`) no mencionan HCD: en el transcript real de agy 5eb8c2ae el agente implementó tras aprobar el plan sin proponer unidad, y lo mismo vale para Claude, Codex, OpenCode y Pi.
2. `recordPlanEntryActivity` (`adapters/primary/cli/cmd_hook.go:1540`) registra siempre `claude/user/plan_entry`; desde HCD-099 `planEntryFromPrompt` también se dispara por `/plan` en agy (y por Codex con señal), así que la entrada de otro agente cuenta como de Claude y puede ocultar el aviso de `mem doctor` «claude · user · plan_entry: sin ejercerse».
3. `mem doctor` marca `agy · user · plan_entry: agy "1.5.28" sin comprobar` porque `agyVerifiedSeries` (`adapters/primary/setup/agy_setup.go`) solo tiene 1.4; HCD-088 dejó sin observar en 1.5 los campos de PreToolUse/PostToolUse (`toolCall.name`, `args.CommandLine`, `args.Path`), la respuesta a `decision` y la llegada de `injectSteps` al transcript (`docs/evidence/hcd088/agy-1.5.25.md`).

Comandos: `go test ./adapters/primary/cli/... ./adapters/primary/setup/... -run 'TestHCD100' -count=1` y `mem doctor`.

## Alcance
Incluido: (1) un párrafo HCD en el protocolo (es, en, respaldo Go y la sección «Unidades HCD» de las instrucciones MCP en `adapters/primary/cli/cmd_install.go`): antes de cambiar código, `mem hcd show --json`; sin unidad activa, proponer tipo, carril y título (skill `hcd`) y esperar confirmación; la persona puede descartarlo. (2) En el §7 del método de plan (es, en y la plantilla embebida): al aprobarse el plan, antes de ejecutar, la misma comprobación HCD. (3) `recordPlanEntryActivity` recibe el agente: `hook plan-entered` sigue como `claude`; `planEntryFromPrompt` usa el agente del hook (`--agent` o el del dialecto). (4) Sonda real de agy 1.5.28 con el método de HCD-015/HCD-088 (hooks del proyecto en `.agents/hooks.json`, proyecto y almacén temporales, sin tocar `~/.gemini/config` ni sesiones de la persona), evidencia en `docs/evidence/hcd100/agy-1.5.28.md` y serie `1.5` en `agyVerifiedSeries` si el contrato se confirma.

Excluido: bloquear la edición sin HCD (sigue siendo una instrucción); cambiar las reglas de trabajo fijadas (`gomemory-workrules-v4`); reescribir el resto del protocolo; declarar compatible la serie 1.5 si la sonda muestra un cambio de contrato (en ese caso, el doctor lo explica y la serie queda fuera).

## ¿Qué pasa si no lo hacemos?
Los agentes siguen implementando tras aprobar un plan sin proponer HCD salvo que la persona lo pida; `mem doctor` puede dar por ejercido el canal de plan de Claude con entradas de agy y ocultar una rotura real; y el doctor sigue marcando agy 1.5.28 como problema sin corrección posible.

## Alternativa más barata
Solo el párrafo del protocolo, sin tocar el método de plan ni la telemetría. Se descarta: el método de plan es lo que el agente tiene delante justo al aprobar, y la telemetría y la serie son cambios de pocas líneas que dejan el doctor veraz.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Telemetría: `planEntryFromPrompt` registra el agente real y `plan-entered` sigue como claude en `adapters/primary/cli/cmd_hook.go` → go test ./adapters/primary/cli -run 'TestHCD100PlanEntryAgent|TestRecordPlanEntryActivity' -count=1
- [x] 2. Protocolo con HCD en `infrastructure/templates/locales/{es,en}/get_context.md.tmpl` y el respaldo Go → go test ./adapters/primary/cli -run 'TestHCD100Protocol' -count=1
- [x] 3. Método de plan con la comprobación HCD al aprobar en `infrastructure/templates/atomic-plan-method.md` y `locales/{es,en}/atomic_plan.md.tmpl` → go test ./adapters/primary/cli -run 'TestHCD100PlanMethod' -count=1
- [x] 4. Serie agy 1.5 comprobada con evidencia `docs/evidence/hcd100/agy-1.5.28.md` en `adapters/primary/setup/agy_setup.go` → go test ./adapters/primary/setup -run 'TestHCD100AgySeries' -count=1
- [x] 5. Sonda real de agy 1.5.28 en `docs/evidence/hcd100/agy-1.5.28.md` (observación manual, sin rojo automatizable): PreToolUse/PostToolUse con toolCall.name y args, respuesta a decision e injectSteps en el transcript → manual: sesión agy -p con hooks del proyecto
- [x] 6. Regresión final (sin rojo: comprueba que nada se rompió) en `adapters/` y `tests/` → go vet ./... && go test ./... -count=1

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-10 04:49 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD100PlanEntryAgent|TestRecordPlanEntryActivity' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd100_test.go:14:15: undefined: planEntryFromPromptFor
      adapters/primary/cli/hcd100_test.go:31:13: undefined: promptHookAgent
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-10 04:49 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD100PlanEntryAgent|TestRecordPlanEntryActivity' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.279s
- 2026-12-10 04:49 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD100Protocol' -count=1` (salida 1)
      --- FAIL: TestHCD100ProtocolMentionsHCD (0.00s)
          hcd100_test.go:31: es: el protocolo no menciona "HCD"
          hcd100_test.go:31: es: el protocolo no menciona "mem hcd show"
          hcd100_test.go:31: es: el protocolo no menciona "hcd"
          hcd100_test.go:31: en: el protocolo no menciona "HCD"
          hcd100_test.go:31: en: el protocolo no menciona "mem hcd show"
          hcd100_test.go:31: en: el protocolo no menciona "hcd"
          hcd100_test.go:31: go: el protocolo no menciona "HCD"
          hcd100_test.go:31: go: el protocolo no menciona "mem hcd show"
          hcd100_test.go:31: go: el protocolo no menciona "hcd"
          hcd100_test.go:31: es-rt: el protocolo no menciona "HCD"
          hcd100_test.go:31: es-rt: el protocolo no menciona "mem hcd show"
          hcd100_test.go:31: es-rt: el protocolo no menciona "hcd"
      FAIL
      FAIL	mem/adapters/primary/cli	0.282s
      FAIL
- 2026-12-10 04:50 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD100Protocol' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.309s
- 2026-12-10 04:50 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD100Protocol' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.368s
- 2026-12-10 04:50 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD100PlanMethod' -count=1` (salida 1)
      --- FAIL: TestHCD100PlanMethodMentionsHCD (0.00s)
          hcd100_test.go:47: atomic-plan-method.md: el método de plan no menciona "mem hcd show"
          hcd100_test.go:47: atomic-plan-method.md: el método de plan no menciona "hcd"
          hcd100_test.go:47: locales/es/atomic_plan.md.tmpl: el método de plan no menciona "mem hcd show"
          hcd100_test.go:47: locales/es/atomic_plan.md.tmpl: el método de plan no menciona "hcd"
          hcd100_test.go:47: locales/en/atomic_plan.md.tmpl: el método de plan no menciona "mem hcd show"
          hcd100_test.go:47: locales/en/atomic_plan.md.tmpl: el método de plan no menciona "hcd"
      FAIL
      FAIL	mem/adapters/primary/cli	0.283s
      FAIL
- 2026-12-10 04:50 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD100PlanMethod' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.249s
- 2026-12-10 04:52 -05:00 · tarea 5 · manual · caducada
      Sonda real agy 1.5.28 en /tmp/hcd100-agy/project con .agents/hooks.json del proyecto (grupo hcd100-probe) y GOMEMORY_DATA_HOME temporal, sin tocar ~/.gemini/config; conversación a35a04fb. PreToolUse/PostToolUse traen toolCall.name (run_command, write_file, read_file) y args.CommandLine/args.Path; deny con reason llega al modelo y no dispara PostToolUse; sin salida ejecuta; {} sin decision deniega con motivo vacío (primera pasada); injectSteps de PreInvocation 0 y 1 (HCD100_MARK_INV_0/1) y el bootstrap de gomemory aparecen en transcript_full.jsonl. Detalle en docs/evidence/hcd100/agy-1.5.28.md.
- 2026-12-10 04:52 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/setup -run 'TestHCD100AgySeries' -count=1` (salida 1)
      --- FAIL: TestHCD100AgySeries (0.00s)
          hcd100_agy_series_test.go:15: 1.5.28 debe ser compatible
          hcd100_agy_series_test.go:15: 1.5.0 debe ser compatible
          hcd100_agy_series_test.go:25: el resumen del doctor no cita la evidencia de 1.5: 1.4.x (docs/evidence/hcd015/agy-native.md)
      FAIL
      FAIL	mem/adapters/primary/setup	0.184s
      FAIL
- 2026-12-10 04:52 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup -run 'TestHCD100AgySeries' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.183s
- 2026-12-10 04:52 -05:00 · tarea 6 · falló · caducada · `go vet ./... && go test ./... -count=1` (salida 1)
      ok  	mem/adapters/secondary/hostbind	0.311s
      ok  	mem/adapters/secondary/i18n	0.145s
      ok  	mem/adapters/secondary/launcher	0.593s
      ok  	mem/adapters/secondary/persistence	30.121s
      ok  	mem/adapters/secondary/release	0.565s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.164s
      ok  	mem/adapters/secondary/speckit	0.135s
      ok  	mem/adapters/secondary/tokens	0.141s
      ok  	mem/adapters/secondary/usage	0.132s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	55.896s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.277s
      ok  	mem/domain/i18n	0.138s
      ok  	mem/infrastructure	1.912s
      ok  	mem/tests/contract	100.553s
      ok  	mem/tests/integration	52.832s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-10 04:56 -05:00 · tarea 6 · verde · caducada · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.442s
      ok  	mem/adapters/secondary/hostbind	0.267s
      ok  	mem/adapters/secondary/i18n	0.120s
      ok  	mem/adapters/secondary/launcher	0.557s
      ok  	mem/adapters/secondary/persistence	30.042s
      ok  	mem/adapters/secondary/release	0.544s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.159s
      ok  	mem/adapters/secondary/speckit	0.122s
      ok  	mem/adapters/secondary/tokens	0.104s
      ok  	mem/adapters/secondary/usage	0.100s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	57.463s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.248s
      ok  	mem/domain/i18n	0.108s
      ok  	mem/infrastructure	1.811s
      ok  	mem/tests/contract	101.547s
      ok  	mem/tests/integration	54.940s
      ?   	mem/version	[no test files]
- 2026-12-10 04:58 -05:00 · tarea 5 · manual · vigente
      La sonda observa el contrato de hooks de agy 1.5.28 (conversación a35a04fb, /tmp/hcd100-agy/probe.ndjson y transcript_full.jsonl), que no depende del código del repositorio: los cambios posteriores (tests de series, docs, CHANGELOG) no la alteran. Hallazgos vigentes: toolCall.name y args.CommandLine/args.Path en PreToolUse y PostToolUse; deny con reason llega al modelo sin PostToolUse; sin salida ejecuta; {} sin decision deniega; injectSteps de PreInvocation 0 y 1 en el transcript. Detalle en docs/evidence/hcd100/agy-1.5.28.md.
- 2026-12-10 04:59 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD100PlanEntryAgent|TestRecordPlanEntryActivity' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.270s
- 2026-12-10 04:59 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD100Protocol' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.273s
- 2026-12-10 04:59 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD100PlanMethod' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.261s
- 2026-12-10 04:59 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/setup -run 'TestHCD100AgySeries' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.169s
- 2026-12-10 04:59 -05:00 · tarea 6 · verde · vigente · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.182s
      ok  	mem/adapters/secondary/hostbind	0.309s
      ok  	mem/adapters/secondary/i18n	0.148s
      ok  	mem/adapters/secondary/launcher	0.637s
      ok  	mem/adapters/secondary/persistence	30.765s
      ok  	mem/adapters/secondary/release	0.568s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.177s
      ok  	mem/adapters/secondary/speckit	0.133s
      ok  	mem/adapters/secondary/tokens	0.136s
      ok  	mem/adapters/secondary/usage	0.132s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	57.896s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.257s
      ok  	mem/domain/i18n	0.141s
      ok  	mem/infrastructure	1.681s
      ok  	mem/tests/contract	108.453s
      ok  	mem/tests/integration	56.280s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 71875a680917.
