# verify -- pierde las comillas de los argumentos y puede dar un verde falso

ID: HCD-119
Tipo: fix
Carril: fast
Motivo: Fix con reproducción clara y sin decisiones abiertas

## Intención
Que mem hcd verify -- <args> ejecute exactamente el comando que la persona escribió, conservando cada argumento aunque contenga espacios o metacaracteres de shell

## Reproducción
En un repo temporal con un archivo de texto que contiene `a` (mem 2.74.4, almacén aislado):

- `mem hcd verify --task 1 -- sh -c 'grep zzz <archivo> | wc -l'` registra verde (salida 0) aunque `grep` no encuentra nada: se ejecuta `sh -c grep zzz <archivo> | wc -l`.
- `mem hcd verify --task 1 -- go test ./x -run 'A|B'` ejecuta `go test ./x -run A | B` (salida 127).
- `mem hcd verify --task 1 -- sh -c 'exit 3'` ejecuta `sh -c exit 3` y registra verde.

Causa: `parse()` (adapters/primary/cli/hcd/execute.go) une los argumentos tras `--` con `strings.Join(…, " ")` y `Workspace.Run` pasa el resultado a `sh -c` (`cmd /C` en Windows), que vuelve a interpretar `|`, `;`, `&&`, comillas y espacios.

Comprobación automática: una prueba de `parse` y otra de extremo a extremo con `verify -- sh -c '<cmd que falla> | cat'` que hoy dan verde y deben dar rojo.

## Alcance
Incluido: `parse()` en adapters/primary/cli/hcd/execute.go: con un solo argumento tras `--` se conserva como cadena de shell (uso actual y documentado); con dos o más, cada argumento se entrecomilla antes de unirlos para que el shell reciba exactamente lo escrito. Pruebas en adapters/primary/cli/hcd.
Excluido: el MCP `hcd_verify` (ya recibe una sola cadena), `Workspace.Run` salvo lo que decida Q1, el defecto «--stale/analyze ven estado viejo hasta show» (no se reproduce, memoria 2697) y la evidencia histórica (auditada: sin verdes falsos por esta causa).

## ¿Qué pasa si no lo hacemos?
Una comprobación escrita con argumentos separados puede registrar un verde falso (la salida es la del último comando del pipe) y la unidad se cerraría con evidencia que no prueba nada. El gate de evidencia de HCD deja de ser fiable para esa forma de uso.

## Alternativa más barata
Solo documentar «pasa el comando como una sola cadena»: no evita el verde falso, porque la forma con argumentos sigue aceptándose en silencio. Rechazar dos o más argumentos rompería el uso existente de `-- go test ./...`.


## Aclaraciones
- [x] Q1. ¿Qué hacer en Windows con dos o más argumentos tras --, dado que Go reescapa las comillas al lanzar cmd /C? → Rechazar si hay riesgo (recomendada): en Windows, con 2 o más argumentos tras -- y alguno con espacios o metacaracteres de cmd, error claro que pide pasar el comando como una sola cadena; Workspace.Run no cambia

## Checklist
- [x] 1. La reproducción ya no falla: `verify -- sh -c '<grep que falla> | cat'` registra rojo, no verde (adapters/primary/cli/hcd/hcd119_verify_args_test.go) → `go test ./adapters/primary/cli/hcd -run TestHCD119VerifyArgsSinVerdeFalso -count=1`
- [x] 2. `joinCommand` entrecomilla cada argumento para sh (comilla simple POSIX, incluida la comilla interna) y conserva una sola cadena tal cual (adapters/primary/cli/hcd/execute.go) → `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandPOSIX -count=1`
- [x] 3. En Windows (Q1), con 2+ argumentos y alguno con espacios o metacaracteres de cmd, `parse` devuelve un error que pide una sola cadena; sin riesgo, los une con espacios (adapters/primary/cli/hcd/execute.go) → `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandWindows -count=1`
- [x] 4. Sin regresiones en el paquete y vet limpio (adapters/primary/cli/hcd/execute_test.go) → `go vet ./... && go test ./adapters/primary/cli/... ./application/usecases/... -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 18:26 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli/hcd -run TestHCD119VerifyArgsSinVerdeFalso -count=1` (salida 1)
      --- FAIL: TestHCD119VerifyArgsSinVerdeFalso (0.65s)
          hcd119_verify_args_test.go:32: `sh -c 'exit 3'` quedó "verified": los argumentos perdieron sus comillas
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	1.340s
      FAIL
- 2026-12-19 18:27 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandPOSIX -count=1` (salida 1)
      # mem/adapters/primary/cli/hcd [mem/adapters/primary/cli/hcd.test]
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:55:15: undefined: joinCommand
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:65:15: undefined: joinCommand
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:84:18: undefined: joinCommand
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:96:18: undefined: joinCommand
      FAIL	mem/adapters/primary/cli/hcd [build failed]
      FAIL
- 2026-12-19 18:27 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandWindows -count=1` (salida 1)
      # mem/adapters/primary/cli/hcd [mem/adapters/primary/cli/hcd.test]
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:55:15: undefined: joinCommand
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:65:15: undefined: joinCommand
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:84:18: undefined: joinCommand
      adapters/primary/cli/hcd/hcd119_verify_args_test.go:96:18: undefined: joinCommand
      FAIL	mem/adapters/primary/cli/hcd [build failed]
      FAIL
- 2026-12-19 18:27 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandPOSIX -count=1` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.289s
- 2026-12-19 18:27 -05:00 · tarea 4 · verde · caducada · `go vet ./... && go test ./adapters/primary/cli/... ./application/usecases/... -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	34.377s
      ok  	mem/adapters/primary/cli/clikit	0.204s
      ok  	mem/adapters/primary/cli/hcd	22.729s
      ok  	mem/adapters/primary/cli/review	2.789s
      ok  	mem/adapters/primary/cli/socratica	2.303s
      ok  	mem/application/usecases	89.841s
- 2026-12-19 18:27 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandWindows -count=1` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.259s
- 2026-12-19 18:27 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli/hcd -run TestHCD119VerifyArgsSinVerdeFalso -count=1` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	1.629s
- 2026-12-19 18:32 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli/hcd -run TestHCD119VerifyArgsSinVerdeFalso -count=1` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	1.293s
- 2026-12-19 18:32 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandPOSIX -count=1` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.313s
- 2026-12-19 18:32 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli/hcd -run TestHCD119JoinCommandWindows -count=1` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.229s
- 2026-12-19 18:32 -05:00 · tarea 4 · verde · vigente · `go vet ./... && go test ./adapters/primary/cli/... ./application/usecases/... -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	33.129s
      ok  	mem/adapters/primary/cli/clikit	0.173s
      ok  	mem/adapters/primary/cli/hcd	21.933s
      ok  	mem/adapters/primary/cli/review	2.845s
      ok  	mem/adapters/primary/cli/socratica	2.216s
      ok  	mem/application/usecases	87.544s

## Siguiente
Cerrada con aprobación sobre la revisión a580d1eec6ed.
