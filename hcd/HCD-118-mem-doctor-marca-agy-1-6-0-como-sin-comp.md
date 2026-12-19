# mem doctor marca agy 1.6.0 como sin comprobar: sondear el contrato de hooks en la serie 1.6

ID: HCD-118
Tipo: fix
Carril: fast
Motivo: Fix con reproducción clara y sin decisiones abiertas; mismo patrón que HCD-088 y HCD-100

## Intención
Que mem doctor diga la verdad sobre agy 1.6.0: observar en una sesión real si el contrato de hooks se mantiene y, si es así, añadir la serie 1.6 a agyVerifiedSeries con su evidencia

## Reproducción
Con agy 1.6.0 instalado (`agy --version`) y los hooks de gomemory en `~/.gemini/config/hooks.json`, `mem doctor --fix` sigue contando 1 problema: `agy · user · plan_entry` sale `outdated` con `NoRemedy` y el detalle `agy "1.6.0" sin comprobar; contrato de hooks comprobado en 1.4.x (docs/evidence/hcd015/agy-native.md), 1.5.x (docs/evidence/hcd100/agy-1.5.28.md)`. La causa es `agyVerifiedSeries` (`adapters/primary/setup/agy_setup.go:190`), que solo lista 1.4 y 1.5 (decisión de HCD-088, Q1: cada serie entra con su evidencia de sesión real).

Observado además: en una ejecución en frío, `mem doctor --json` informó `agy ""`. `agyInstalledVersion` corta `agy --version` a los 500 ms; en caliente tarda unos 0,15 s. Se incluye en la unidad (Q1).

Comandos: `mem doctor --json` y `go test ./adapters/primary/setup -run 'TestHCD118' -count=1`.

## Alcance
Incluido: (1) sonda real de agy 1.6.0 con el método de HCD-015, HCD-088 y HCD-100: proyecto y `GOMEMORY_DATA_HOME` temporales, grupo de prueba en el archivo de hooks del proyecto temporal (`/tmp/hcd118-agy/project`) que guarda la entrada de cada evento, `agy -p` con un prompt sintético (comando permitido, comando denegado, escritura y lectura), sin tocar `~/.gemini/config` ni capturar credenciales ni historial; registrar en `docs/evidence/hcd118/agy-1.6.0.md` los campos de `SessionStart`, `PreInvocation`, `PreToolUse`, `PostToolUse` y `Stop`, `toolCall.name` y `args`, la respuesta a `decision` (`deny`, sin salida, `allow`) y la llegada de `injectSteps` al transcript. (2) Si el contrato se mantiene, añadir `{"1.6", "docs/evidence/hcd118/agy-1.6.0.md"}` a `agyVerifiedSeries` con un test `TestHCD118AgySeries`, y pasar a 1.7 los tests que usan 1.6 como ejemplo de serie sin comprobar (`hcd088_agy_version_test.go`, `hcd015_agy_setup_test.go`, `hcd100_agy_series_test.go`). (3) Q1: subir a 2 s el plazo de `agyInstalledVersion` (`adapters/primary/setup/agy_setup.go`), con un test que simula un `agy` lento.

Excluido: declarar compatible la serie 1.6 si la sonda muestra un cambio en el contrato (en ese caso se documenta, el doctor lo sigue marcando y se abre otra unidad para adaptar `planAgyHookFor`); cambiar el criterio de HCD-088 de aceptar solo series comprobadas; tocar la configuración global de agy de la persona.

## ¿Qué pasa si no lo hacemos?
`mem doctor` y `mem doctor --fix` siguen contando un problema que nadie puede corregir con un comando, y ese ruido permanente oculta problemas reales. Además, nadie sabría si agy 1.6 cambió el contrato de hooks en el que se apoya gomemory (deny en `PreToolUse`, `injectSteps`, `toolCall.args`).

## Alternativa más barata
Añadir 1.6 a `agyVerifiedSeries` sin observar nada. Se descarta porque afirma una compatibilidad que nadie comprobó, justo lo que HCD-088 decidió evitar. La sonda cuesta una sesión `agy -p` corta en un proyecto temporal.


## Aclaraciones
- [x] Q1. ¿Se incluye en HCD-118 ampliar el plazo de agyInstalledVersion (hoy 500 ms) para que una primera llamada lenta a agy --version no dé versión vacía en mem doctor? → 1 — Incluir: subir el plazo a 2 s (recomendada)

## Checklist
- [x] 1. La reproducción ya no falla: la serie 1.6 figura en `agyVerifiedSeries` con evidencia en `adapters/primary/setup/agy_setup.go` → go test ./adapters/primary/setup -run '^TestHCD118AgySeries$' -count=1
- [x] 2. Sonda real de agy 1.6.0 registrada en `docs/evidence/hcd118/agy-1.6.0.md` (observación manual, sin rojo automatizable): campos de los cinco eventos, toolCall.name y args, respuesta a decision e injectSteps en el transcript → manual: sesión agy -p con hooks del proyecto en un proyecto temporal
- [x] 3. Subir a 2 s el plazo de `agyInstalledVersion` en `adapters/primary/setup/agy_setup.go` → go test ./adapters/primary/setup -run '^TestHCD118AgyVersionLenta$' -count=1
- [x] 4. Pasar a 1.7 la serie de ejemplo sin comprobar en `adapters/primary/cli/hcd088_agy_version_test.go`, `adapters/primary/setup/hcd015_agy_setup_test.go` y `adapters/primary/setup/hcd100_agy_series_test.go` → go test ./adapters/primary/cli ./adapters/primary/setup -run 'AgyVersion|SeriesComprobadas|TestHCD100AgySeries' -count=1
- [x] 5. Regresión final (sin rojo: comprueba que nada se rompió) en `adapters/` y `tests/` → go vet ./... && go test ./... -count=1

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 18:12 -05:00 · tarea 2 · manual · caducada
      Sonda real agy 1.6.0 (conversación 7d0b80f6) en proyecto y GOMEMORY_DATA_HOME temporales: llegaron SessionStart, PreInvocation (invocationNum 0-4), PreToolUse x4, PostToolUse x3 (el denegado no lo dispara) y Stop (fullyIdle true); toolCall.name run_command/write_file/read_file con CommandLine y Path; deny con reason bloqueó echo HCD118_DENY; injectSteps HCD118_MARK_INV_0..4 y el mensaje de mem hook agy PreInvocation en transcript_full.jsonl; los payloads pasados a mem hook agy responden injectSteps/allow/{}. Evidencia: docs/evidence/hcd118/agy-1.6.0.md
- 2026-12-19 18:12 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/setup -run ^TestHCD118AgySeries$ -count=1` (salida 1)
      --- FAIL: TestHCD118AgySeries (0.00s)
          hcd118_agy_series_test.go:17: 1.6.0 debe ser compatible
          hcd118_agy_series_test.go:17: 1.6.12 debe ser compatible
          hcd118_agy_series_test.go:27: el resumen del doctor no cita la evidencia de 1.6: 1.4.x (docs/evidence/hcd015/agy-native.md), 1.5.x (docs/evidence/hcd100/agy-1.5.28.md)
      FAIL
      FAIL	mem/adapters/primary/setup	0.369s
      FAIL
- 2026-12-19 18:13 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/setup -run ^TestHCD118AgyVersionLenta$ -count=1` (salida 1)
      --- FAIL: TestHCD118AgyVersionLenta (1.20s)
          hcd118_agy_series_test.go:35: plazo de agy --version demasiado corto para un arranque en frío: 500ms
          hcd118_agy_series_test.go:47: agy lento (1 s): versión "", se esperaba 1.6.0
      FAIL
      FAIL	mem/adapters/primary/setup	1.395s
      FAIL
- 2026-12-19 18:13 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup -run ^TestHCD118AgySeries$ -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.219s
- 2026-12-19 18:13 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/setup -run ^TestHCD118AgyVersionLenta$ -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	1.305s
- 2026-12-19 18:13 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli ./adapters/primary/setup -run AgyVersion|SeriesComprobadas|TestHCD100AgySeries -count=1` (salida 127)
      sh: TestHCD100AgySeries: command not found
      sh: SeriesComprobadas: command not found
- 2026-12-19 18:13 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli ./adapters/primary/setup -run 'AgyVersion|SeriesComprobadas|TestHCD100AgySeries' -count=1` (salida 1)
      --- FAIL: TestBuildFixPlan_AgyVersionSinComprobarNoPropone (0.01s)
          hcd088_agy_version_test.go:33: precondición: agy 1.6.0 debe salir outdated: {Arm:gomemory Agent:agy Scope:user Kind:plan_entry State:ok Detail:hooks de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestBuildFixPlan_AgyVersionSinComprobarNoPropone1029008273/001/.gemini/config/hooks.json; sin compresión automática de salidas ni aviso tras compactar NoRemedy:false}
      --- FAIL: TestDoctorRemedies_AgyVersionSinComprobar (0.01s)
          hcd088_agy_version_test.go:64: el informe debe decir qué falta:
              ✓ Sin problemas: todos los canales activos funcionan.
          hcd088_agy_version_test.go:83: --json no debe dar remedio a una versión sin comprobar: [{Agent:agy State:ok Remedio:}]
      FAIL
      FAIL	mem/adapters/primary/cli	0.377s
      --- FAIL: TestInspectAgyEntry_SeriesComprobadas (0.00s)
          hcd015_agy_setup_test.go:252: "1.6.0": debe salir outdated y sin corrección automática: {Arm:gomemory Agent:agy Scope:user Kind:plan_entry State:ok Detail:hooks de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestInspectAgyEntry_SeriesComprobadas4068659275/001/.gemini/config/hooks.json; sin compresión automática de salidas ni aviso tras compactar NoRemedy:false}
          hcd015_agy_setup_test.go:255: "1.6.0": el detalle debe nombrar las series comprobadas y su evidencia: hooks de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestInspectAgyEntry_SeriesComprobadas4068659275/001/.gemini/config/hooks.json; sin compresión automática de salidas ni aviso tras compactar
      --- FAIL: TestHCD100AgySeries (0.00s)
          hcd100_agy_series_test.go:20: 1.6.0 no se comprobó y sale como compatible
      FAIL
      FAIL	mem/adapters/primary/setup	1.355s
      FAIL
- 2026-12-19 18:13 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli ./adapters/primary/setup -run 'AgyVersion|SeriesComprobadas|TestHCD100AgySeries' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.408s
      ok  	mem/adapters/primary/setup	1.335s
- 2026-12-19 18:13 -05:00 · tarea 5 · verde · caducada · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	11.345s
      ok  	mem/adapters/secondary/hostbind	0.385s
      ok  	mem/adapters/secondary/i18n	0.177s
      ok  	mem/adapters/secondary/launcher	0.607s
      ok  	mem/adapters/secondary/persistence	35.952s
      ok  	mem/adapters/secondary/release	0.606s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.234s
      ok  	mem/adapters/secondary/speckit	0.211s
      ok  	mem/adapters/secondary/tokens	0.133s
      ok  	mem/adapters/secondary/usage	0.132s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	90.532s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.380s
      ok  	mem/domain/i18n	0.135s
      ok  	mem/infrastructure	3.170s
      ok  	mem/tests/contract	141.431s
      ok  	mem/tests/integration	76.364s
      ?   	mem/version	[no test files]
- 2026-12-19 18:16 -05:00 · tarea 2 · manual · caducada
      Re-observación tras los cambios de código: mem compilado desde la rama (go build ./infrastructure) responde a los payloads reales de agy 1.6.0 guardados por la sonda (conversación 7d0b80f6): SessionStart → injectSteps con la memoria, PreInvocation → injectSteps ephemeralMessage, PreToolUse (run_command echo HCD118_OK y HCD118_DENY) → {"decision":"allow"}, PostToolUse y Stop → {}. Con ese binario, mem doctor --json da problems 0 y agy plan_entry ok. Observación de agy en docs/evidence/hcd118/agy-1.6.0.md
- 2026-12-19 18:16 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup -run ^TestHCD118AgySeries$ -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.188s
- 2026-12-19 18:16 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/setup -run ^TestHCD118AgyVersionLenta$ -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	1.280s
- 2026-12-19 18:17 -05:00 · tarea 2 · manual · vigente
      Sin cambios de código desde la re-observación anterior (solo se reformuló la ruta del proyecto temporal en el Alcance): mem de la rama responde a los payloads reales de agy 1.6.0 (conversación 7d0b80f6) con injectSteps en SessionStart/PreInvocation, {"decision":"allow"} en PreToolUse y {} en PostToolUse/Stop; mem doctor --json con ese binario da problems 0 y agy plan_entry ok. Observación de agy en docs/evidence/hcd118/agy-1.6.0.md
- 2026-12-19 18:17 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/setup -run ^TestHCD118AgySeries$ -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.198s
- 2026-12-19 18:17 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/setup -run ^TestHCD118AgyVersionLenta$ -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	1.353s
- 2026-12-19 18:17 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli ./adapters/primary/setup -run 'AgyVersion|SeriesComprobadas|TestHCD100AgySeries' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.388s
      ok  	mem/adapters/primary/setup	1.338s
- 2026-12-19 18:17 -05:00 · tarea 5 · verde · vigente · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	10.523s
      ok  	mem/adapters/secondary/hostbind	0.244s
      ok  	mem/adapters/secondary/i18n	0.187s
      ok  	mem/adapters/secondary/launcher	0.544s
      ok  	mem/adapters/secondary/persistence	37.313s
      ok  	mem/adapters/secondary/release	0.586s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.246s
      ok  	mem/adapters/secondary/speckit	0.217s
      ok  	mem/adapters/secondary/tokens	0.109s
      ok  	mem/adapters/secondary/usage	0.107s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	89.331s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.388s
      ok  	mem/domain/i18n	0.199s
      ok  	mem/infrastructure	2.613s
      ok  	mem/tests/contract	140.189s
      ok  	mem/tests/integration	75.417s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 29813df3eea3.
