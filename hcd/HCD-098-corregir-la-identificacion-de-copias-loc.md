# Corregir la identificación de copias locales de mem en Windows

ID: HCD-098
Tipo: fix
Carril: fast
Motivo: El CI real muestra que la copia no entró en el inventario; primero se aísla la causa sin cambiar protecciones ni el contrato de borrado.

## Intención
Mantener los checks de Windows y corregir la intermitencia que deja copias legítimas de mem sin retirar durante la desinstalación y SessionStart.

## Reproducción
GitHub Actions, job Windows del `push` a `main` en `04545cd`: [run 48194655601, intento 1](https://github.com/Sayoner-000/gomemory/actions/runs/48194655601/attempts/1) falla en `TestSessionStart_RetiraLaCopiaYAvisaUnaVez`; el [intento 2](https://github.com/Sayoner-000/gomemory/actions/runs/48194655601/attempts/2) falla en `TestUninstallRemovesFullInstallation`. En el segundo, el inventario contiene la integración, `.memory` y la memoria del proyecto, pero no `mem.exe`. El log no registra un intento de borrado de ese ejecutable. Aislar en Windows con `go test ./tests/contract ./tests/integration -run '^(TestSessionStart_RetiraLaCopiaYAvisaUnaVez|TestUninstallRemovesFullInstallation)$' -count=1 -v` y capturar si falló la lectura inicial, el arranque de `mem version`, el plazo de la sonda o la comprobación de su salida. No hay error de Windows ni estado de la sonda en los logs anteriores y no está demostrada una causa común a ambos tests.

Diagnóstico con el código de `04545cd` instrumentado solo en una rama temporal:

- [Run 48200316153](https://github.com/Sayoner-000/gomemory/actions/runs/48200316153): pasó la suite Go completa de Windows y pasaron 12 repeticiones de cada prueba afectada. La sonda de versión más lenta registrada tardó 831 ms.
- [Run 48201492313](https://github.com/Sayoner-000/gomemory/actions/runs/48201492313): pasaron 16 repeticiones por prueba con contención de CPU acotada. La sonda más lenta registrada tardó 1,567 s, por debajo del plazo de 2 s. No hubo errores de lectura, ejecución ni interpretación de versión registrados.
- [Run 48203825514](https://github.com/Sayoner-000/gomemory/actions/runs/48203825514) (rama temporal `diag/hcd-098-windows-load`, ya retirada): 12 repeticiones por prueba en paralelo con `./adapters/primary/cli ./adapters/secondary/persistence ./application/usecases` más `go test ./... -count=1`, con traza a archivo (`HCD098_PROBE_LOG`) sobre las 68 invocaciones de `identifyVersion`: p50 = 27 ms, p95 = 761 ms y máximo = 1,797 s (90 % del plazo de 2 s, 66× la mediana) en `TestUninstallRemovesFullInstallation`. Cero errores en `os.Lstat`, cero errores transitorios de `CreateProcess` (errno 5/32/33) y cero errores en `removeBinaryFile`.

Causa raíz acotada: `identifyVersion` lanza siempre un subproceso `<bin> version` bajo un plazo de 2 s. En Windows, arrancar un ejecutable Go recién copiado bajo carga paralela (escaneo en acceso de Defender + I/O de la suite) tarda hasta ~1,8–2+ s y vence el plazo, dejando fuera del inventario una copia legítima de `gomemory`. Reproducción determinista portable: `go test ./adapters/primary/cli -run '^TestIdentifyVersion_HCD098' -count=1` verifica que `identifyVersion` identifique un binario Go real de `gomemory` por `debug/buildinfo` sin lanzar subproceso cuando lleva `-X mem/version.Version`, y que un binario Go de `gomemory` sin `-ldflags` reintente una vez si su primer arranque en frío vence el plazo, mientras un ejecutable ajeno nunca se reintenta ni se reconoce.

## Alcance
Incluido: identificar por qué no se reconoce la copia legítima, registrar una regresión que falle por esa causa y corregir la ruta afectada. Conservar la identificación de gomemory antes de borrar y volver a validar ambos tests y el CI completo en Windows. Integrar la corrección y HCD-097 en el mismo PR antes de etiquetar v2.70.1, según la decisión de la persona.

Excluido: cambiar la protección de `main`, saltar el check de Windows, convertir fallos a éxitos, aumentar plazos sin medir o borrar ejecutables cuya identidad no se comprobó. HCD-039 ya cubre los bloqueos transitorios que ocurren después de reconocer la copia; no cambiar ese mecanismo sin evidencia que lo relacione con estos fallos.

Normas: Constitución §§10, 17 y 20 (pruebas, puertas y controles intactos); Playbook HCD §§7–9 (chequeos acotados, rojo observado y evidencia vigente).

## ¿Qué pasa si no lo hacemos?
El CI obligatorio en Windows puede bloquear la integración o la publicación de revisiones que no cambian código Go. Una copia local sin identificar puede permanecer tras la desinstalación.

## Alternativa más barata
Relanzar el job sin cambiar nada no distingue las causas y ya produjo dos fallos distintos. Instrumentar primero la reproducción acotada permite introducir solo la corrección que demuestre el rojo.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → `go test ./adapters/primary/cli -run '^TestIdentifyVersion_HCD098' -count=1`
- [x] 2. Regresión completa y compilación Windows en verde → `go vet ./... && GOOS=windows go vet ./... && GOMEMORY_HOOK_BUDGET_MS=2000 go test -race ./adapters/primary/cli ./tests/contract ./tests/integration -count=1` (regresión final sin rojo propio)

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-08 20:28 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run "^TestIdentifyVersion_HCD098" -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/local_copy_test.go:181:11: undefined: identifyVersionWith
      adapters/primary/cli/local_copy_test.go:199:11: undefined: identifyVersionWith
      adapters/primary/cli/local_copy_test.go:212:14: undefined: identifyVersionWith
      adapters/primary/cli/local_copy_test.go:228:14: undefined: identifyVersionWith
      adapters/primary/cli/local_copy_test.go:251:14: undefined: parseVersionFromLDFlags
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-08 20:29 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run "^TestIdentifyVersion_HCD098" -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	2.551s
- 2026-12-08 20:29 -05:00 · tarea 2 · verde · vigente · `go vet ./... && GOOS=windows go vet ./... && GOMEMORY_HOOK_BUDGET_MS=2000 go test -race ./adapters/primary/cli ./tests/contract ./tests/integration -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	78.363s
      ok  	mem/tests/contract	120.831s
      ok  	mem/tests/integration	172.817s

## Siguiente
Cerrada con aprobación sobre la revisión c626e56ed798.
