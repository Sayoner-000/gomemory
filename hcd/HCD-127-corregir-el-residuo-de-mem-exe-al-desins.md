# Corregir el residuo de mem.exe al desinstalar en Windows

ID: HCD-127
Tipo: fix
Carril: fast
Motivo: Regresión acotada observada en CI del PR 53

## Intención
Evitar que uninstall --all deje el ejecutable global en el perfil de Windows y comprobar la retirada sin debilitar el contrato.

## Reproducción
PR #53, ejecución 50957900242, job 157312990484, 40c6f2135364: TestUninstall_SistemaSinRastros:181 observó .local/bin/mem.exe en HOME tras éxito de uninstall --all. Un fallo de os.Rename hace que se programe del sobre el original, aunque la ruta siga ocupada. El log no identifica el error de Windows; también podría faltar la identificación del ejecutable.

## Alcance
Incluido: retirada inmediata de la ruta del ejecutable en uso en Windows, limpieza diferida del temporal y pruebas. Nota de versión del arreglo.
Excluido: modificar timeouts, políticas de CI, identificación de terceros o relajar el contrato.

## Antecedentes e impacto
HCD-039 ya reintenta borrados transitorios; HCD-098 trata la identificación y no prueba la causa de este caso. HCD-080 conserva el contrato sin rastros. Reutilizar atomicfs.Replace de acuerdo con §16.1, sin dependencias nuevas. Impacto: planProject y binaryAnchor.Remove.

## ¿Qué pasa si no lo hacemos?
Se puede anunciar éxito dejando mem.exe instalado e incluso borrar después una reinstalación en la misma ruta.

## Alternativa más barata
Repetir el job u omitir el control de residuos no elimina la carrera.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Impedir el borrado diferido del original en adapters/primary/cli/uninstall_plan.go y cubrir bloqueo y éxito → go test ./adapters/primary/cli -run TestRetireRunningBinary -count=1
- [x] 2. Validar la desinstalación en tests/contract/lifecycle_uninstall_test.go, la compilación de adapters/primary/cli/uninstall_binary_windows_test.go y CHANGELOG.md (regresión final sin rojo propio; ejecución nativa en CI del PR) → pruebas de CLI y contrato más compilación cruzada.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-21 22:02 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run TestRetireRunningBinary -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/uninstall_binary_scope_test.go:24:12: undefined: retireRunningBinary
      adapters/primary/cli/uninstall_binary_scope_test.go:29:12: undefined: retireRunningBinary
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-21 22:02 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run TestRetireRunningBinary -count=1` (salida 1)
      --- FAIL: TestRetireRunningBinary (0.00s)
          uninstall_binary_scope_test.go:25: falló el traslado: error=<nil>, borrado programado="/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestRetireRunningBinary3105334004/001/mem.exe"
      FAIL
      FAIL	mem/adapters/primary/cli	0.786s
      FAIL
- 2026-12-21 22:02 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run TestRetireRunningBinary -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.425s
- 2026-12-21 22:03 -05:00 · tarea 2 · verde · caducada · `d=$(mktemp -d) && GOOS=windows GOARCH=amd64 go test -c -o "$d/cli.test.exe" ./adapters/primary/cli && go test ./adapters/primary/cli ./tests/contract -run "TestRetireRunningBinary|TestUninstall|TestPlanBinaries" -count=1 && python3 scripts/verify_docs.py && git diff --check` (salida 0)
      ok  	mem/adapters/primary/cli	0.542s
      ok  	mem/tests/contract	10.302s
      Guías HTML, versiones y enlaces locales correctos.
- 2026-12-21 22:06 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run TestRetireRunningBinary -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.423s
- 2026-12-21 22:06 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run TestRetireRunningBinary -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.357s
- 2026-12-21 22:06 -05:00 · tarea 2 · verde · vigente · `d=$(mktemp -d) && GOOS=windows GOARCH=amd64 go test -c -o "$d/cli.test.exe" ./adapters/primary/cli && go test ./adapters/primary/cli ./tests/contract -run "TestRetireRunningBinary|TestUninstall|TestPlanBinaries" -count=1 && python3 scripts/verify_docs.py && git diff --check` (salida 0)
      ok  	mem/adapters/primary/cli	0.466s
      ok  	mem/tests/contract	10.008s
      Guías HTML, versiones y enlaces locales correctos.

## Fusión
work_revision: 69328e57ca99
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: sin hallazgos
Se extrajo la operación original sin cambiar su comportamiento para observar el rojo funcional: con un destino inexistente devolvía éxito y programaba el borrado del original. El cambio reutiliza atomicfs.Replace y solo permite diferir el borrado del temporal. Si el traslado es imposible (por ejemplo entre volúmenes), informa del error. No cambian plazos ni criterios de aceptación. Impacto: 9 pruebas y 0 ciclos.

Pruebas locales completas, vet, race focalizado y compilación cruzada correctos. La prueba específica de bloqueo y el contrato original requieren la ejecución en Windows del PR #53. No se conoce el error exacto del SO en el primer run.

## Siguiente
Cerrada con aprobación sobre la revisión 69328e57ca99.
