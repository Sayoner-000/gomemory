# Integrar en main las correcciones del ACR acr_11132420 que quedaron en una rama sin fusionar

ID: HCD-093
Tipo: fix
Carril: fast
Motivo: Hallazgos ya definidos y revisados por el ACR acr_11132420; solo hay que llevarlos al main actual con sus pruebas, sin decisiones abiertas

## Intención
Que `main` incluya los cierres C-001 a C-008 del ACR `acr_11132420`, que viven solo en la rama local `fix/acr-11132420` (92b1cc6, 2026-10-23) y nunca se fusionaron: escritura de configuración sin sustituir enlaces, escritura duradera, publicación del binario en Windows, compresión de logs de `go test`, binario global desde la copia del proyecto, instalación en un HOME enlazado y aviso de spec-kit enlazado. Cada fallo se comprueba antes en `main`.

Origen: revisión de ramas sin fusionar del 2026-12-07 (memoria 2494). No hay memoria ni unidad que decidiera descartar esa rama; parece olvidada. El código cambió desde octubre y el parche no aplica tal cual, así que se reescribe sobre el `main` actual.

## Reproducción
Comprobado en `main` (250e574 + v2.67.1) por inspección del código, con un test por hallazgo que falla antes del cambio:
1. C-001/C-005: `WriteConfigFile` (`adapters/primary/setup/claude_settings_file.go`) renombra el temporal sobre la ruta recibida aunque sea un enlace simbólico: sustituye el enlace de la persona por un archivo normal, y un enlace colgante pasa a ser un archivo. `InstallPlugin` escribe con `WriteConfigFile`, así que un archivo del plugin enlazado también se sustituye.
2. C-002: `WriteConfigFile` no hace `Sync` del temporal antes del `rename` y publica con `os.Rename` en vez de `atomicfs.Replace` (el que ya usa el resto del proyecto, con reintento ante bloqueos transitorios en Windows).
3. C-003: `publishBinary` (`adapters/primary/cli/cmd_update.go`) en Windows aparta el binario instalado ante cualquier fallo del primer `rename` (también un temporal ausente), y si no puede restaurarlo descarta ese error.
4. C-004: `goTestBoundary` (`adapters/secondary/compression/native/log.go`) toma como frontera cualquier `FAIL` u `ok` en prosa, y una aserción como «el estado es ok pero…» cierra antes de tiempo el bloque protegido del test fallido.
5. C-006: `binRefFor` (`adapters/primary/cli/binref.go`) usa `exec.LookPath`, que en Windows devuelve `exec.ErrDot` desde la copia del proyecto aunque haya un `mem` global; `lookPathGlobal` ya existe en `main` pero esta función no la usa.
6. C-007, para cualquier agente (no solo Claude, a petición de la persona): en el HOME, install, update y uninstall obtienen las rutas de configuración de agente con `ProjectConfigPath`, que rechaza un directorio o archivo enlazado desde dotfiles (`~/.claude`, `~/.opencode`, `~/.cursor`, `~/opencode.json`, `~/.mcp.json`…). Solo `ClaudeSettingsPath` y `ClaudePluginDir` lo seguían, cada uno con su propia copia de la regla; `configpath.ForRoot` ya la tiene en general y solo la usa `persistence`.
7. C-008: `refreshSpeckitConstitution` (`adapters/primary/cli/seeds.go`) calla si `.specify` está enlazado: la persona no sabe que su copia de spec-kit quedó sin actualizar.

Comprobación de la reproducción: `go test ./adapters/primary/setup ./adapters/primary/cli ./adapters/secondary/compression/native -run 'TestHCD093' -count=1`.

## Alcance
Incluido: los siete puntos de la reproducción con la corrección del ACR adaptada al código actual: `WriteConfigFile` rechaza con error una ruta que es enlace simbólico (quien deba seguirlo lo resuelve antes con `GlobalConfigPath`), hace `Sync` del temporal y publica con `atomicfs.Replace`; `publishBinary` solo aparta el binario si el error es de permiso (`fs.ErrPermission`) e informa si no puede restaurarlo, con la lógica de Windows en una función que recibe el `rename` para probarla en cualquier sistema; `goTestBoundary` reconoce los resúmenes de paquete por su forma (`FAIL<tab>pkg`, `ok<espacios><tab>pkg<tab>0.1s` o `(cached)`); `binRefFor` usa `lookPathGlobal`; un helper agnóstico `AgentConfigPath(root, rel...)` en `setup` (= `configpath.ForRoot`: en el HOME sigue el enlace, en un proyecto lo rechaza) que usan todas las rutas de configuración de agente bajo root —`ClaudeSettingsPath`, `ClaudePluginDir` y `.mcp.json` de Claude; los archivos opencode.json y .opencode.json de la raíz; `.cursor/mcp.json`; los envoltorios de constitución y plan atómico; las skills y comandos de spec-kit en `.claude` y `.opencode`; y en `cli` la limpieza de install y la retirada de uninstall (archivos de agente, configuraciones MCP y envoltorios)—, mientras `ProjectConfigPath` queda para lo que es del proyecto y no de un agente (`.gitignore`, `.specify`); `refreshSpeckitConstitution` avisa con ⚠ (sin el selector de variación que prohíbe la guarda de emojis) cuando no puede seguir la ruta. Como `setup` pasa a usar `atomicfs`, el cruce `adapters/primary/setup -> adapters/secondary/atomicfs` se justifica en `primaryToSecondary` de `tests/contract/layer_rules_test.go`, como ya lo está el de `cli`. Tests `TestHCD093*` en los paquetes afectados, adaptados de los de la rama. La regla de rutas queda descrita en `docs/architecture.md` y `docs/lessons.md`. Al cerrar, se borra la rama local `fix/acr-11132420`.

Excluido: otros escritores de archivos que no pasan por `WriteConfigFile`; cambiar la regla de `ProjectConfigPath` o `GlobalConfigPath`; nuevos hallazgos que no estén en el ACR `acr_11132420`.

Normas aplicables: Constitución §5 (persistencia y escrituras atómicas), §10 (pruebas) y §15 (seguridad: no seguir enlaces fuera del ámbito); Playbook HCD-DEF-01, HCD-TDD-01 y HCD-EVIDENCE-01.

## ¿Qué pasa si no lo hacemos?
`mem install`/`update` siguen pudiendo sustituir por archivos normales configuraciones enlazadas desde dotfiles (la persona pierde el enlace sin aviso), un corte de luz puede dejar una configuración vacía, un `mem update` fallido en Windows puede dejar el binario apartado sin decirlo, la compresión de logs de CI puede recortar el detalle de un test fallido, y en Windows los hooks pueden quedar apuntando a la copia del proyecto.

## Alternativa más barata
Fusionar la rama `fix/acr-11132420` tal cual: no aplica limpia sobre el código actual (todos sus archivos cambiaron desde octubre) y arrastraría un `main` de hace seis semanas. Reescribir los siete cambios con sus tests es poco código.

## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->

## Checklist
- [x] 1. La reproducción ya no falla → `go test ./adapters/primary/setup ./adapters/primary/cli ./adapters/secondary/compression/native -run 'TestHCD093' -count=1`
- [x] 2. Hacer que `WriteConfigFile` rechace rutas que son enlaces (C-001, C-005) → `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileRechazaEnlaces$' -count=1`
- [x] 3. Hacer `Sync` y publicar con `atomicfs.Replace` en `WriteConfigFile` (C-002; sin rojo observable: el corte de luz no se reproduce en un test, la prueba protege modo y temporales) → `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileConservaModoSinTemporales$' -count=1`
- [x] 4. Seguir en el HOME, y rechazar en un proyecto, la configuración enlazada de cualquier agente con `AgentConfigPath` (C-007) → `go test ./adapters/primary/setup -run '^TestHCD093(AgentConfigAgnostico|InstallClaudeCodeHomeEnlazado)$' -count=1 && go test ./adapters/primary/cli -run '^TestHCD093CursorConfigAgnostico$' -count=1`
- [x] 5. Limitar el apartado de `publishBinary` a errores de permiso e informar si no restaura (C-003) → `go test ./adapters/primary/cli -run '^TestHCD093PublishBinaryWindows$' -count=1`
- [x] 6. Reconocer los resúmenes de `go test` por su forma (C-004) → `go test ./adapters/secondary/compression/native -run '^TestHCD093GoTestBoundaryPorForma$' -count=1`
- [x] 7. Usar `lookPathGlobal` en `binRefFor` (C-006; el rojo solo es observable en Windows, donde `exec.LookPath` devuelve `ErrDot`; en Unix la prueba protege la regla) → `go test ./adapters/primary/cli -run '^TestHCD093BinRefForDesdeLaCopia$' -count=1`
- [x] 8. Avisar cuando la constitución de spec-kit no se puede actualizar por un enlace (C-008) → `go test ./adapters/primary/cli -run '^TestHCD093SpeckitEnlazadoAvisa$' -count=1`
- [x] 9. Pasar la regresión completa → `go build ./... && go vet ./... && go test -race ./... -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 17:22 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli ./adapters/secondary/compression/native -run 'TestHCD093' -count=1` (salida 1)
          hcd093_test.go:111: el ámbito del HOME debe seguir el enlace: /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD093InstallClaudeCodeHomeEnlazado2236678142/001/.claude es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
      FAIL
      FAIL	mem/adapters/primary/setup	0.287s
      --- FAIL: TestHCD093PublishBinaryWindows (0.00s)
          --- FAIL: TestHCD093PublishBinaryWindows/otro_fallo_no_aparta_el_instalado (0.00s)
              hcd093_test.go:38: no debe apartar el binario instalado: [[mem.tmp mem.exe] [mem.exe mem.exe.old] [mem.tmp mem.exe] [mem.exe.old mem.exe]]
          --- FAIL: TestHCD093PublishBinaryWindows/no_restaurar_se_informa (0.00s)
              hcd093_test.go:55: debe informar que el anterior quedó en mem.exe.old: rename mem.tmp: permission denied
      --- FAIL: TestHCD093SpeckitEnlazadoAvisa (0.00s)
          hcd093_test.go:112: debe avisar de que no se actualizó: ""
      FAIL
      FAIL	mem/adapters/primary/cli	0.406s
      --- FAIL: TestHCD093GoTestBoundaryPorForma (0.00s)
          hcd093_test.go:21: "": la línea 1 del bloque debe conservarse: "    x_test.go:31: el estado es ok pero esperaba 2"
          hcd093_test.go:21: "": la línea 3 del bloque debe conservarse: "    x_test.go:33: detalle final"
          hcd093_test.go:21: "Linux\tgo test\t2026-10-22T12:00:00Z ": la línea 1 del bloque debe conservarse: "Linux\tgo test\t2026-10-22T12:00:00Z     x_test.go:31: el estado es ok pero esperaba 2"
          hcd093_test.go:21: "Linux\tgo test\t2026-10-22T12:00:00Z ": la línea 3 del bloque debe conservarse: "Linux\tgo test\t2026-10-22T12:00:00Z     x_test.go:33: detalle final"
      FAIL
      FAIL	mem/adapters/secondary/compression/native	0.281s
      FAIL
- 2026-12-07 17:22 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileRechazaEnlaces$' -count=1` (salida 1)
      --- FAIL: TestHCD093WriteConfigFileRechazaEnlaces (0.00s)
          --- FAIL: TestHCD093WriteConfigFileRechazaEnlaces/enlace_a_un_archivo (0.00s)
              hcd093_test.go:37: debe rechazar la ruta enlazada
          --- FAIL: TestHCD093WriteConfigFileRechazaEnlaces/enlace_colgante (0.00s)
              hcd093_test.go:50: debe rechazar el enlace colgante
          --- FAIL: TestHCD093WriteConfigFileRechazaEnlaces/archivo_del_plugin_enlazado (0.00s)
              hcd093_test.go:67: debe rechazar el archivo enlazado
      FAIL
      FAIL	mem/adapters/primary/setup	0.177s
      FAIL
- 2026-12-07 17:22 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestHCD093InstallClaudeCodeHomeEnlazado$' -count=1` (salida 1)
      --- FAIL: TestHCD093InstallClaudeCodeHomeEnlazado (0.00s)
          hcd093_test.go:111: el ámbito del HOME debe seguir el enlace: /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD093InstallClaudeCodeHomeEnlazado1057220407/001/.claude es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
      FAIL
      FAIL	mem/adapters/primary/setup	0.172s
      FAIL
- 2026-12-07 17:22 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD093PublishBinaryWindows$' -count=1` (salida 1)
      --- FAIL: TestHCD093PublishBinaryWindows (0.00s)
          --- FAIL: TestHCD093PublishBinaryWindows/otro_fallo_no_aparta_el_instalado (0.00s)
              hcd093_test.go:38: no debe apartar el binario instalado: [[mem.tmp mem.exe] [mem.exe mem.exe.old] [mem.tmp mem.exe] [mem.exe.old mem.exe]]
          --- FAIL: TestHCD093PublishBinaryWindows/no_restaurar_se_informa (0.00s)
              hcd093_test.go:55: debe informar que el anterior quedó en mem.exe.old: rename mem.tmp: permission denied
      FAIL
      FAIL	mem/adapters/primary/cli	0.259s
      FAIL
- 2026-12-07 17:22 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/secondary/compression/native -run '^TestHCD093GoTestBoundaryPorForma$' -count=1` (salida 1)
      --- FAIL: TestHCD093GoTestBoundaryPorForma (0.00s)
          hcd093_test.go:21: "": la línea 1 del bloque debe conservarse: "    x_test.go:31: el estado es ok pero esperaba 2"
          hcd093_test.go:21: "": la línea 3 del bloque debe conservarse: "    x_test.go:33: detalle final"
          hcd093_test.go:21: "Linux\tgo test\t2026-10-22T12:00:00Z ": la línea 1 del bloque debe conservarse: "Linux\tgo test\t2026-10-22T12:00:00Z     x_test.go:31: el estado es ok pero esperaba 2"
          hcd093_test.go:21: "Linux\tgo test\t2026-10-22T12:00:00Z ": la línea 3 del bloque debe conservarse: "Linux\tgo test\t2026-10-22T12:00:00Z     x_test.go:33: detalle final"
      FAIL
      FAIL	mem/adapters/secondary/compression/native	0.121s
      FAIL
- 2026-12-07 17:22 -05:00 · tarea 8 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD093SpeckitEnlazadoAvisa$' -count=1` (salida 1)
      --- FAIL: TestHCD093SpeckitEnlazadoAvisa (0.00s)
          hcd093_test.go:112: debe avisar de que no se actualizó: ""
      FAIL
      FAIL	mem/adapters/primary/cli	0.245s
      FAIL
- 2026-12-07 17:23 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileRechazaEnlaces$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.208s
- 2026-12-07 17:23 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileConservaModoSinTemporales$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.183s
- 2026-12-07 17:23 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093InstallClaudeCodeHomeEnlazado$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.647s
- 2026-12-07 17:23 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD093PublishBinaryWindows$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.282s
- 2026-12-07 17:23 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/secondary/compression/native -run '^TestHCD093GoTestBoundaryPorForma$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/compression/native	0.155s
- 2026-12-07 17:23 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD093BinRefForDesdeLaCopia$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.275s
- 2026-12-07 17:24 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD093SpeckitEnlazadoAvisa$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.274s
- 2026-12-07 17:24 -05:00 · tarea 9 · falló · caducada · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 1)
        ○ .claude/settings.json: no encontrado
        ○ .claude/settings.json: sin permisos de gomemory
        ○ opencode.json: sin permisos de gomemory
        ○ envoltorios nativos: no encontrados
      Resumen:
        ✓ Integración de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition373352428/003
        ✓ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition373352428/003/mem (copia v2.67.1)
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ Memoria 1 eliminada
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) de el proyecto "001-ae43bfc7788290fc".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) por garbage collection de el proyecto "001-ae43bfc7788290fc".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      FAIL
      FAIL	mem/tests/contract	140.409s
      ok  	mem/tests/integration	197.979s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-07 17:29 -05:00 · tarea 9 · verde · caducada · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.494s
      ok  	mem/adapters/secondary/hostbind	1.295s
      ok  	mem/adapters/secondary/i18n	1.158s
      ok  	mem/adapters/secondary/launcher	1.627s
      ok  	mem/adapters/secondary/persistence	168.304s
      ok  	mem/adapters/secondary/release	1.708s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.279s
      ok  	mem/adapters/secondary/speckit	1.185s
      ok  	mem/adapters/secondary/tokens	1.165s
      ok  	mem/adapters/secondary/usage	1.187s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	160.356s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.696s
      ok  	mem/domain/i18n	1.200s
      ok  	mem/infrastructure	11.090s
      ok  	mem/tests/contract	143.397s
      ok  	mem/tests/integration	201.324s
      ?   	mem/version	[no test files]
- 2026-12-07 17:35 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestHCD093(AgentConfigAgnostico|InstallClaudeCodeHomeEnlazado)$' -count=1 && go test ./adapters/primary/cli -run '^TestHCD093CursorConfigAgnostico$' -count=1` (salida 1)
      --- FAIL: TestHCD093AgentConfigAgnostico (0.00s)
          --- FAIL: TestHCD093AgentConfigAgnostico/HOME_sigue_los_enlaces (0.00s)
              hcd093_test.go:138: constitución (claude, opencode) en el HOME debe seguir el enlace: /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD093AgentConfigAgnosticoHOME_sigue_los_enlaces3246769299/001/.claude es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
      --- FAIL: TestHCD093InstallClaudeCodeHomeEnlazado (0.00s)
          hcd093_test.go:191: el ámbito del HOME debe seguir el enlace: /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD093InstallClaudeCodeHomeEnlazado1150484478/001/.claude es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
      FAIL
      FAIL	mem/adapters/primary/setup	0.268s
      FAIL
- 2026-12-07 17:35 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093(AgentConfigAgnostico|InstallClaudeCodeHomeEnlazado)$' -count=1 && go test ./adapters/primary/cli -run '^TestHCD093CursorConfigAgnostico$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.224s
      ok  	mem/adapters/primary/cli	0.293s
- 2026-12-07 17:36 -05:00 · tarea 9 · verde · caducada · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.735s
      ok  	mem/adapters/secondary/hostbind	1.321s
      ok  	mem/adapters/secondary/i18n	1.171s
      ok  	mem/adapters/secondary/launcher	1.622s
      ok  	mem/adapters/secondary/persistence	165.736s
      ok  	mem/adapters/secondary/release	1.671s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.345s
      ok  	mem/adapters/secondary/speckit	1.198s
      ok  	mem/adapters/secondary/tokens	1.169s
      ok  	mem/adapters/secondary/usage	1.168s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	158.639s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.686s
      ok  	mem/domain/i18n	1.153s
      ok  	mem/infrastructure	11.145s
      ok  	mem/tests/contract	142.137s
      ok  	mem/tests/integration	198.597s
      ?   	mem/version	[no test files]
- 2026-12-07 17:40 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileRechazaEnlaces$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.174s
- 2026-12-07 17:40 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileConservaModoSinTemporales$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.176s
- 2026-12-07 17:40 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD093(AgentConfigAgnostico|InstallClaudeCodeHomeEnlazado)$' -count=1 && go test ./adapters/primary/cli -run '^TestHCD093CursorConfigAgnostico$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.206s
      ok  	mem/adapters/primary/cli	0.287s
- 2026-12-07 17:40 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD093PublishBinaryWindows$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.697s
- 2026-12-07 17:40 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/secondary/compression/native -run '^TestHCD093GoTestBoundaryPorForma$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/compression/native	0.142s
- 2026-12-07 17:40 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD093BinRefForDesdeLaCopia$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.257s
- 2026-12-07 17:40 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD093SpeckitEnlazadoAvisa$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.251s
- 2026-12-07 17:40 -05:00 · tarea 9 · verde · caducada · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.693s
      ok  	mem/adapters/secondary/hostbind	1.272s
      ok  	mem/adapters/secondary/i18n	1.129s
      ok  	mem/adapters/secondary/launcher	1.567s
      ok  	mem/adapters/secondary/persistence	167.904s
      ok  	mem/adapters/secondary/release	1.640s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.234s
      ok  	mem/adapters/secondary/speckit	1.133s
      ok  	mem/adapters/secondary/tokens	1.130s
      ok  	mem/adapters/secondary/usage	1.109s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	161.988s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.659s
      ok  	mem/domain/i18n	1.126s
      ok  	mem/infrastructure	11.315s
      ok  	mem/tests/contract	146.537s
      ok  	mem/tests/integration	203.162s
      ?   	mem/version	[no test files]
- 2026-12-07 17:43 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli ./adapters/secondary/compression/native -run 'TestHCD093' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.302s
      ok  	mem/adapters/primary/cli	0.340s
      ok  	mem/adapters/secondary/compression/native	0.192s
- 2026-12-07 17:44 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/setup ./adapters/primary/cli ./adapters/secondary/compression/native -run 'TestHCD093' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.209s
      ok  	mem/adapters/primary/cli	0.258s
      ok  	mem/adapters/secondary/compression/native	0.123s
- 2026-12-07 17:44 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileRechazaEnlaces$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.202s
- 2026-12-07 17:44 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/setup -run '^TestHCD093WriteConfigFileConservaModoSinTemporales$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.168s
- 2026-12-07 17:44 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/setup -run '^TestHCD093(AgentConfigAgnostico|InstallClaudeCodeHomeEnlazado)$' -count=1 && go test ./adapters/primary/cli -run '^TestHCD093CursorConfigAgnostico$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.179s
      ok  	mem/adapters/primary/cli	0.269s
- 2026-12-07 17:44 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD093PublishBinaryWindows$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.222s
- 2026-12-07 17:44 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/secondary/compression/native -run '^TestHCD093GoTestBoundaryPorForma$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/compression/native	0.190s
- 2026-12-07 17:44 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD093BinRefForDesdeLaCopia$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.233s
- 2026-12-07 17:44 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD093SpeckitEnlazadoAvisa$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.278s
- 2026-12-07 17:44 -05:00 · tarea 9 · verde · vigente · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.511s
      ok  	mem/adapters/secondary/hostbind	1.299s
      ok  	mem/adapters/secondary/i18n	1.157s
      ok  	mem/adapters/secondary/launcher	1.606s
      ok  	mem/adapters/secondary/persistence	169.012s
      ok  	mem/adapters/secondary/release	1.661s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.240s
      ok  	mem/adapters/secondary/speckit	1.156s
      ok  	mem/adapters/secondary/tokens	1.161s
      ok  	mem/adapters/secondary/usage	1.151s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	160.562s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.709s
      ok  	mem/domain/i18n	1.153s
      ok  	mem/infrastructure	11.830s
      ok  	mem/tests/contract	141.971s
      ok  	mem/tests/integration	198.940s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión de3b1ce4d809.
