# Retirar el código Go específico de Windows nativo

ID: HCD-135
Tipo: technical
Carril: fast
Motivo: Continuación de HCD-134 con la decisión ya tomada (retirar y luego publicar); sin decisiones abiertas

## Intención
El binario solo compila para Unix (Linux, WSL, macOS): sin archivos *_windows.go ni ramas runtime.GOOS==windows en producción, y GOOS=windows falla al compilar con un mensaje que remite a WSL


## Alcance
Incluido: guarda de compilación `!unix` en `version/` (en `infrastructure/` no se vería: sus dependencias fallan antes); borrar los `*_windows.go`; eliminar `adapters/secondary/atomicfs`, que en Unix solo reenvía a `os.Rename`, `os.ReadFile` y `os.Remove` (HCD-QUALITY-03); etiquetas de compilación `unix`; ramas `runtime.GOOS == "windows"` de producción en `adapters/primary/cli` (cmd_update, binref, uninstall_plan, hook_expand, cmd_mcp_code_tools, hcd/execute), `adapters/secondary` (hcdfiles/workspace, persistence/globalstore, persistence/socratica_dispatch_lock) e `infrastructure/container.go`; los tests que ejercitan ese código; CHANGELOG.
Excluido: el reconocimiento defensivo de texto con forma Windows (`%VAR%` y `pwsh`/`powershell` en `domain/shield.go`, `cmd.exe`/`.exe` en `adapters/secondary/hostbind/hostbind.go`, `mem.exe` en hooks ajenos de `adapters/primary/setup/`): protege contra entradas, no depende de la plataforma. El script `.ps1` de la extensión de Spec Kit (`pwsh` también existe en Linux). Los `t.Skip` por Windows en tests que no tocan código retirado: son inertes. La dependencia indirecta `github.com/charmbracelet/x/windows` (la trae bubbletea y solo se compila para Windows).

Decisión de la persona (2026-12-22): «Retirarlo y luego publicar». Sigue a HCD-134 (Windows nativo fuera del CI, el release y las docs) y deja sin efecto el soporte de HCD-038, HCD-039, HCD-092, HCD-094, HCD-098 y HCD-127.

Normas: constitución `c6817f49005c` (no se añaden ni actualizan dependencias; HCD-DEPS-01 no aplica); playbook `7b71397043de` (HCD-QUALITY-02: menos ramas ad hoc en flujos compartidos; HCD-QUALITY-07).

## ¿Qué pasa si no lo hacemos?
Queda código muerto que nadie prueba (sin CI Windows desde HCD-134), con ramas por plataforma en flujos compartidos que hay que leer y mantener; y un `GOOS=windows` compila un binario sin soporte.

## Alternativa más barata
Dejar el código y solo publicar. La persona la descartó de forma explícita.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Añadir la guarda version/unsupported_platform.go → GOOS=windows go build ./infrastructure falla citando WSL
- [x] 2. Borrar los 11 archivos *_windows.go y uninstall_binary_windows_test.go → git ls-files '*_windows*.go' vacío y go build ./... OK
- [x] 3. Cambiar las etiquetas //go:build !windows por unix y quitar windows de move_other.go → no quedan etiquetas con windows
- [x] 4. Quitar las ramas Windows de cmd_update.go (asset zip, mem.exe, publishBinaryWindows) y sus tests → go test ./adapters/primary/cli -run Update verde
- [x] 5. Quitar las ramas Windows de binref.go, uninstall_plan.go, hook_expand.go, cmd_mcp_code_tools.go y hcd/execute.go → go test ./adapters/primary/... verde
- [x] 6. Quitar las ramas Windows de workspace.go, globalstore.go, socratica_dispatch_lock.go y container.go → go test ./adapters/secondary/... ./infrastructure/... verde
- [x] 7. Ajustar los tests de contrato e integración que esperan assets Windows → go test ./tests/... verde
- [x] 8. Añadir la entrada al CHANGELOG → la entrada existe
- [x] 9. Comprobar el árbol completo → go vet y go test ./... verdes y 0 runtime.GOOS==windows en producción

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 21:22 -05:00 · tarea 1 · rojo observado · caducada · `GOOS=windows go build -o /dev/null ./infrastructure 2>&1 | grep WSL` (salida 1)
- 2026-12-22 21:28 -05:00 · tarea 4,5,6,7,9 · verde · vigente · `test -z "$(gofmt -l adapters application domain infrastructure tests version)" && ! grep -rnE "GOOS (==|!=) \"windows\"|goos == \"windows\"" --include="*.go" --exclude="*_test.go" . && go vet ./... && GOMEMORY_HOOK_BUDGET_MS=2000 go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	9.570s
      ok  	mem/adapters/secondary/hostbind	0.256s
      ok  	mem/adapters/secondary/i18n	0.175s
      ok  	mem/adapters/secondary/launcher	0.678s
      ok  	mem/adapters/secondary/persistence	37.328s
      ok  	mem/adapters/secondary/release	0.545s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.172s
      ok  	mem/adapters/secondary/speckit	0.112s
      ok  	mem/adapters/secondary/tokens	0.161s
      ok  	mem/adapters/secondary/usage	0.091s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	67.701s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.332s
      ok  	mem/domain/i18n	0.177s
      ok  	mem/infrastructure	2.473s
      ok  	mem/tests/contract	110.943s
      ok  	mem/tests/integration	62.815s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión c1b3aabd0326.

## Fusión
work_revision: c1b3aabd0326
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: omitida: Vía rápida sin señales; el diff de producción Go suma 71 líneas y quita 835, ningún archivo tocado pasa de 1000 líneas (el mayor es cmd_mcp_setup.go, con 952) y `mem hcd impact --cycles` da 0 ciclos con cobertura completa
