# Retirar Windows nativo del CI, el release y la documentación

ID: HCD-134
Tipo: technical
Carril: fast
Motivo: Cambio de CI/release/docs con decisiones ya resueltas en el plan (alcance, macOS se mantiene, aviso WSL)

## Intención
El CI y el release dejan de producir y probar Windows; el instalador TS rechaza win32 remitiendo a WSL; la protección de main no exige el job Windows; las docs vigentes soportan Linux, WSL y macOS


## Alcance
Incluido: CI y protección; Release; Instalador TS; install.sh; Documentación; Verificación
Excluido: el código Go específico de Windows (`*_windows.go`, ramas `runtime.GOOS == "windows"`, `publishBinaryWindows` en `cmd_update.go`), la plantilla `.ps1` de speckit y el historial (`specs/`, `hcd/`, `docs/audits/`, entradas antiguas del CHANGELOG). macOS (darwin) se mantiene como plataforma Unix soportada.

Decisión de la persona (plan del 2026-12-22): alcance CI + release + instalador TS + docs; macOS se mantiene; aviso en CHANGELOG/INSTALLATION que redirige a WSL. Cambia la dirección de unidades anteriores que mantenían Windows nativo (HCD-038, HCD-039, HCD-092, HCD-094, HCD-098, HCD-127): el proyecto deja de certificar Windows nativo y su coste de CI.

Normas: constitución `c6817f49005c` (§0, política de dependencias: solo se retira `fflate`, no se añade ni actualiza nada, así que HCD-DEPS-01 no aplica); playbook `7b71397043de` (HCD-FLOW-01 carril por riesgo, HCD-TASK-01).

## ¿Qué pasa si no lo hacemos?
Cada PR sigue pagando el job `windows-latest` (el más lento y con más fallos específicos de plataforma) y la protección de `main` sigue exigiéndolo; el release sigue publicando y documentando un binario que ya no se quiere soportar.

## Alternativa más barata
Quitar solo el job de CI y dejar el zip en el release. Se descarta: publicaría un binario Windows sin ninguna prueba, peor que no publicarlo.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Eliminar el job windows de test.yml → no queda windows-latest en .github/
- [x] 2. Quitar "Windows (Go y binario del release)" de required checks de main → la API lista 2 contexts
- [x] 3. Quitar windows, ignore y format_overrides de .goreleaser.yml → goreleaser check OK
- [x] 4. Verificar goreleaser build --snapshot → 4 binarios linux/darwin
- [x] 5. Cambiar los tests win32 de core.test.mjs y bootstrap.test.mjs para que esperen el rechazo WSL → rojo
- [x] 6. Quitar las ramas win32 de core.ts, bootstrap.ts y cli.ts → npm --prefix installer test verde
- [x] 7. Retirar fflate si queda sin uso → npm ci && typecheck verdes
- [x] 8. Cambiar el mensaje de SO no soportado para que remita a WSL → bash -n OK
- [x] 9. Editar README.md e INSTALLATION.md → sin mem_windows
- [x] 10. Editar docs/MANUAL.md y docs/README.md → sin instrucciones de Windows nativo
- [x] 11. Editar las 4 guías HTML v2.78 → verify_docs.py OK
- [x] 12. Añadir la entrada en CHANGELOG.md → la entrada existe
- [x] 13. Buscar mem_windows|windows-latest en CI, release, instalador y docs vigentes → 0 resultados
- [x] 14. Abrir PR y confirmar checks verdes sin Windows → 2 required en verde

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 20:46 -05:00 · tarea 1 · rojo observado · caducada · `! grep -rn "windows-latest" .github/` (salida 1)
      .github/workflows/test.yml:151:    runs-on: windows-latest
- 2026-12-22 20:46 -05:00 · tarea 1 · falló · caducada · `! grep -rni "windows-latest\|pwsh" .github/ && python3 -c "import yaml,sys;d=yaml.safe_load(open(\".github/workflows/test.yml\"));assert \"windows\" not in d[\"jobs\"];print(sorted(d[\"jobs\"]))"` (salida 1)
      Traceback (most recent call last):
        File "<string>", line 1, in <module>
      ModuleNotFoundError: No module named 'yaml'
- 2026-12-22 20:46 -05:00 · tarea 1 · verde · caducada · `! grep -rni "windows-latest\|pwsh\|^  windows:" .github/ && ruby -ryaml -e "d=YAML.load_file(%q(.github/workflows/test.yml)); abort if d[%q(jobs)].key?(%q(windows)); puts d[%q(jobs)].keys.sort"` (salida 0)
      core
      go-coverage
      go-race-cli
      go-race-persistence
      go-race-usecases
      go-tests
      plugin-installer
- 2026-12-22 20:46 -05:00 · tarea 3 · rojo observado · caducada · `goreleaser check && ! grep -n "windows\|zip" .goreleaser.yml` (salida 1)
        • checking                                  path=.goreleaser.yml
        • 1 configuration file(s) validated
        • thanks for using GoReleaser!
      21:      - windows
      26:      - goos: windows
      42:      - goos: windows
      44:          - zip
- 2026-12-22 20:46 -05:00 · tarea 3 · verde · caducada · `goreleaser check && ! grep -ni "zip\|goos: windows\|- windows" .goreleaser.yml` (salida 0)
        • checking                                  path=.goreleaser.yml
        • 1 configuration file(s) validated
        • thanks for using GoReleaser!
- 2026-12-22 20:46 -05:00 · tarea 4 · verde · caducada · `goreleaser build --snapshot --clean >/dev/null 2>&1 && ls dist/*/mem* | sort && test "$(ls dist/*/mem* | wc -l | tr -d " ")" = 4 && ! ls dist | grep -i windows` (salida 0)
      dist/mem_darwin_amd64_v1/mem
      dist/mem_darwin_arm64_v8.0/mem
      dist/mem_linux_amd64_v1/mem
      dist/mem_linux_arm64_v8.0/mem
- 2026-12-22 20:47 -05:00 · tarea 5 · rojo observado · caducada · `npm --prefix installer test` (salida 1)
          expected: false,
          operator: 'strictEqual',
          diff: 'simple'
        }
      test at test/core.test.mjs:6:1
      ✖ assets coinciden con GoReleaser y se rechazan plataformas no publicadas (0.690667ms)
        AssertionError [ERR_ASSERTION]: Missing expected exception.
            at TestContext.<anonymous> (file:///Users/josegomezj/home/rcw/gomemory/installer/test/core.test.mjs:10:10)
            at Test.runInAsyncScope (node:internal/test_runner/test:896:14)
            at Test.run (node:internal/test_runner/test:1446:25)
            at Test.start (node:internal/test_runner/test:1306:17)
            at startSubtestAfterBootstrap (node:internal/test_runner/harness:363:17) {
          generatedMessage: false,
          code: 'ERR_ASSERTION',
          actual: undefined,
          expected: /WSL/,
          operator: 'throws',
          diff: 'simple'
        }
- 2026-12-22 20:48 -05:00 · tarea 6 · falló · caducada · `npm --prefix installer test` (salida 1)
            at async TestContext.<anonymous> (file:///Users/josegomezj/home/rcw/gomemory/installer/test/bootstrap.test.mjs:86:5)
            at async Test.run (node:internal/test_runner/test:1453:7)
            at async Test.processPendingSubtests (node:internal/test_runner/test:1018:7) {
          generatedMessage: true,
          code: 'ERR_ASSERTION',
          actual: Error: TAR_BAD_ARCHIVE: Truncated input (needed 134216192 more bytes, only 0 available)
              at Dt (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:3:2682)
              at Xt.warn (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:3:4798)
              at Xt.warn (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:3:41446)
              at [maybeEnd] (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:3:9284)
              at [consumeChunk] (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:3:9506)
              at Ue.<anonymous> (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:3:8758)
              at Ue.emit (node:events:526:24)
              at [emitEnd2] (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:1:8121)
              at [emitEnd] (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:1:7961)
              at Ue.emit (file:///Users/josegomezj/home/rcw/gomemory/installer/node_modules/tar/dist/esm/index.min.js:1:7265),
          expected: /tamaño máximo/,
          operator: 'rejects',
          diff: 'simple'
        }
- 2026-12-22 20:48 -05:00 · tarea 6 · verde · caducada · `npm --prefix installer test` (salida 0)
      ✔ checksum exige una sola entrada de 64 hex y admite mayúsculas (0.092625ms)
      ✔ opciones conservan rutas con espacios y validan antes de escribir (0.904375ms)
      ✔ NDJSON tolera chunks y Unicode, mantiene avisos y exige cierre (0.392166ms)
      ✔ un proceso fallido y un aviso nunca se anuncian como éxito (0.834625ms)
      ✔ el resultado final no puede ocultar avisos previos (0.062875ms)
      ✔ un cierre fail no puede devolver éxito aunque el proceso termine en cero (0.126167ms)
      ✔ sin agentes se expresa explícitamente sin activar autodetección (0.144541ms)
      ✔ CI y pipes no preguntan, NO_COLOR y movimiento son independientes (0.28675ms)
      ✔ NDJSON falla cerrado ante líneas en blanco igual que Go (0.604375ms)
      ✔ mascota fiel al asset compartido, por tema y profundidad de color (6.134083ms)
      ✔ la revelación sin movimiento preserva el texto completo de inmediato (0.419625ms)
      ✔ C-002: mismos casos de resolución de tema que Go (0.31025ms)
      ℹ tests 22
      ℹ suites 0
      ℹ pass 22
      ℹ fail 0
      ℹ cancelled 0
      ℹ skipped 0
      ℹ todo 0
      ℹ duration_ms 589.3785
- 2026-12-22 20:48 -05:00 · tarea 7 · falló · caducada · `cd installer && npm ci --silent && npm run typecheck && ! grep -rn fflate package.json package-lock.json src test` (salida 1)
- 2026-12-22 20:48 -05:00 · tarea 7 · verde · caducada · `cd installer && npm ci --silent && npm run typecheck && ! grep -rn fflate package.json package-lock.json src test` (salida 0)
      > gomemory-installer@0.1.0 typecheck
      > tsc --noEmit
- 2026-12-22 20:48 -05:00 · tarea 8 · rojo observado · caducada · `bash -n scripts/install.sh && grep -q "WSL" scripts/install.sh && ! grep -n "mem_windows" scripts/install.sh` (salida 1)
- 2026-12-22 20:48 -05:00 · tarea 8 · verde · caducada · `bash -n scripts/install.sh && grep -q "WSL" scripts/install.sh && ! grep -n "mem_windows" scripts/install.sh` (salida 0)
- 2026-12-22 20:49 -05:00 · tarea 9 · verde · caducada · `! grep -nE "Invoke-WebRequest|Expand-Archive|GOOS=windows|powershell|mem_windows_amd64\.zip\' from" README.md INSTALLATION.md && grep -q WSL README.md && grep -q WSL INSTALLATION.md` (salida 0)
- 2026-12-22 20:49 -05:00 · tarea 10 · verde · caducada · `! grep -nE "GOOS=windows|mem\.exe. en el PATH|Linux, macOS y Windows|Linux, macOS, Windows|where mem|corren igual en Windows|funcionan en Windows" docs/MANUAL.md docs/README.md && grep -q WSL docs/MANUAL.md` (salida 0)
- 2026-12-22 20:49 -05:00 · tarea 11 · falló · caducada · `python3 scripts/verify_docs.py && python3 -B scripts/test_verify_docs.py >/dev/null && ! grep -nE "mem_windows|PowerShell|install\.ps1|LOCALAPPDATA" docs/Guia-SDD_HCD_GOMEMORY-v2.78.html docs/Guia-Tecnica_GOMEMORY-v2.78.html docs/Manual-Referencia-Developers-GOMEMORY.html docs/Guia-Explicacion-Developers-GOMEMORY.html` (salida 1)
      First list contains 5 additional elements.
      First extra element 0:
      'README.md: destino inexistente o fuera del repositorio: Guia-Rapida-HCD_GOMEMORY-v3.1.html'
      + []
      - ['README.md: destino inexistente o fuera del repositorio: '
      -  'Guia-Rapida-HCD_GOMEMORY-v3.1.html',
      -  'README.md: destino inexistente o fuera del repositorio: '
      -  'Guia-SDD_HCD_GOMEMORY-v3.1.html',
      -  'README.md: destino inexistente o fuera del repositorio: '
      -  'Guia-Tecnica_GOMEMORY-v3.1.html',
      -  'README.md: destino inexistente o fuera del repositorio: '
      -  'Guia-Explicacion-Developers-GOMEMORY.html',
      -  'README.md: destino inexistente o fuera del repositorio: '
      -  'Manual-Referencia-Developers-GOMEMORY.html']
      ----------------------------------------------------------------------
      Ran 5 tests in 0.015s
      FAILED (failures=2)
- 2026-12-22 20:50 -05:00 · tarea 11 · verde · caducada · `python3 scripts/verify_docs.py && ! grep -nE "mem_windows|PowerShell|install\.ps1|LOCALAPPDATA" docs/Guia-SDD_HCD_GOMEMORY-v2.78.html docs/Guia-Tecnica_GOMEMORY-v2.78.html docs/Manual-Referencia-Developers-GOMEMORY.html docs/Guia-Explicacion-Developers-GOMEMORY.html` (salida 0)
      Guías HTML, versiones y enlaces locales correctos.
- 2026-12-22 20:50 -05:00 · tarea 12 · verde · caducada · `awk "/^## \[Unreleased\]/{f=1;next} /^## \[v/{f=0} f" CHANGELOG.md | grep -q "Windows nativo deja de estar soportado.*WSL"` (salida 0)
- 2026-12-22 20:50 -05:00 · tarea 13 · falló · caducada · `! grep -rnE "windows-latest|pwsh|goos: windows|- windows$|format_overrides" .github .goreleaser.yml && ! grep -rnE "win32|fflate|mem\.exe|zip" installer/src installer/package.json && ! grep -nE "Invoke-WebRequest|Expand-Archive|GOOS=windows" README.md INSTALLATION.md docs/MANUAL.md` (salida 1)
      installer/src/core.ts:35:  if (platform === 'win32') throw new Error('Windows nativo no está soportada: instala goMemory dentro de WSL (Linux)');
- 2026-12-22 20:50 -05:00 · tarea 13 · verde · caducada · `! grep -rnE "windows-latest|pwsh|goos: windows|- windows$|format_overrides" .github .goreleaser.yml && test "$(grep -rnE "win32|fflate|mem\.exe|zip" installer/src installer/package.json | grep -vc WSL)" = 0 && ! grep -nE "Invoke-WebRequest|Expand-Archive|GOOS=windows" README.md INSTALLATION.md docs/MANUAL.md` (salida 0)
- 2026-12-22 20:54 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract/ -run "TestReleaseCI" -count=1 && ! grep -rn "windows-latest" .github/` (salida 0)
      ok  	mem/tests/contract	0.360s
- 2026-12-22 20:56 -05:00 · tarea 5,6 · verde · vigente · `npm --prefix installer test` (salida 0)
      ✔ checksum exige una sola entrada de 64 hex y admite mayúsculas (0.222583ms)
      ✔ opciones conservan rutas con espacios y validan antes de escribir (1.055875ms)
      ✔ NDJSON tolera chunks y Unicode, mantiene avisos y exige cierre (0.73675ms)
      ✔ un proceso fallido y un aviso nunca se anuncian como éxito (0.120667ms)
      ✔ el resultado final no puede ocultar avisos previos (0.206542ms)
      ✔ un cierre fail no puede devolver éxito aunque el proceso termine en cero (0.108042ms)
      ✔ sin agentes se expresa explícitamente sin activar autodetección (0.0835ms)
      ✔ CI y pipes no preguntan, NO_COLOR y movimiento son independientes (0.133709ms)
      ✔ NDJSON falla cerrado ante líneas en blanco igual que Go (0.16225ms)
      ✔ mascota fiel al asset compartido, por tema y profundidad de color (2.976709ms)
      ✔ la revelación sin movimiento preserva el texto completo de inmediato (0.397791ms)
      ✔ C-002: mismos casos de resolución de tema que Go (0.642542ms)
      ℹ tests 22
      ℹ suites 0
      ℹ pass 22
      ℹ fail 0
      ℹ cancelled 0
      ℹ skipped 0
      ℹ todo 0
      ℹ duration_ms 718.5575
- 2026-12-22 21:02 -05:00 · tarea 2 · verde · vigente · `test "$(gh api repos/Sayoner-000/gomemory/branches/main/protection/required_status_checks -q ".contexts|sort|join(\"|\")")" = "núcleo Go, cobertura y runner (Linux)|plugin OpenCode e instalador TypeScript"` (salida 0)
- 2026-12-22 21:02 -05:00 · tarea 14 · verde · vigente · `test "$(gh pr checks 57 --required --json name,state -q "[.[]|select(.state==\"SUCCESS\")]|length")" = 2 && test "$(gh pr view 57 --json mergeStateStatus -q .mergeStateStatus)" != BLOCKED` (salida 0)
      hint: if you need to wait for this pull request to be reviewed, merged, or closed before continuing, use this instead of polling:
          gh event listen --resource https://github.com/Sayoner-000/gomemory/pull/57 --event com.github.pull_request.review.submitted.v1,com.github.pull_request.state.changed.v1
        - It prints the first event as a JSON line on stdout and exits; run it again to wait for the next one.
        - Add `--timeout` to stop waiting after a while, for example `--timeout 30m`; it then exits with status 8.
        - Events carry no details; read the pull request to see what changed.
        - It misses changes made before it starts, so read the pull request once it is running.
        - See `gh event listen --help` for other event types.
- 2026-12-22 21:03 -05:00 · tarea 3 · verde · vigente · `goreleaser check && ! grep -ni "zip\|goos: windows\|- windows" .goreleaser.yml` (salida 0)
        • checking                                  path=.goreleaser.yml
        • 1 configuration file(s) validated
        • thanks for using GoReleaser!
- 2026-12-22 21:03 -05:00 · tarea 4 · verde · vigente · `goreleaser build --snapshot --clean >/dev/null 2>&1 && ls dist/*/mem* | sort && test "$(ls dist/*/mem* | wc -l | tr -d " ")" = 4 && ! ls dist | grep -i windows` (salida 0)
      dist/mem_darwin_amd64_v1/mem
      dist/mem_darwin_arm64_v8.0/mem
      dist/mem_linux_amd64_v1/mem
      dist/mem_linux_arm64_v8.0/mem
- 2026-12-22 21:03 -05:00 · tarea 7 · verde · vigente · `cd installer && npm ci --silent && npm run typecheck && ! grep -rn fflate package.json package-lock.json src test` (salida 0)
      > gomemory-installer@0.1.0 typecheck
      > tsc --noEmit
- 2026-12-22 21:03 -05:00 · tarea 8 · verde · vigente · `bash -n scripts/install.sh && grep -q "WSL" scripts/install.sh && ! grep -n "mem_windows" scripts/install.sh` (salida 0)
- 2026-12-22 21:03 -05:00 · tarea 9 · verde · vigente · `! grep -nE "Invoke-WebRequest|Expand-Archive|GOOS=windows|powershell|mem_windows_amd64\.zip\' from" README.md INSTALLATION.md && grep -q WSL README.md && grep -q WSL INSTALLATION.md` (salida 0)
- 2026-12-22 21:03 -05:00 · tarea 10 · verde · vigente · `! grep -nE "GOOS=windows|mem\.exe. en el PATH|Linux, macOS y Windows|Linux, macOS, Windows|where mem|corren igual en Windows|funcionan en Windows" docs/MANUAL.md docs/README.md && grep -q WSL docs/MANUAL.md` (salida 0)
- 2026-12-22 21:03 -05:00 · tarea 11 · verde · vigente · `python3 scripts/verify_docs.py && ! grep -nE "mem_windows|PowerShell|install\.ps1|LOCALAPPDATA" docs/Guia-SDD_HCD_GOMEMORY-v2.78.html docs/Guia-Tecnica_GOMEMORY-v2.78.html docs/Manual-Referencia-Developers-GOMEMORY.html docs/Guia-Explicacion-Developers-GOMEMORY.html` (salida 0)
      Guías HTML, versiones y enlaces locales correctos.
- 2026-12-22 21:03 -05:00 · tarea 12 · verde · vigente · `awk "/^## \[Unreleased\]/{f=1;next} /^## \[v/{f=0} f" CHANGELOG.md | grep -q "Windows nativo deja de estar soportado.*WSL"` (salida 0)
- 2026-12-22 21:03 -05:00 · tarea 13 · verde · vigente · `! grep -rnE "windows-latest|pwsh|goos: windows|- windows$|format_overrides" .github .goreleaser.yml && test "$(grep -rnE "win32|fflate|mem\.exe|zip" installer/src installer/package.json | grep -vc WSL)" = 0 && ! grep -nE "Invoke-WebRequest|Expand-Archive|GOOS=windows" README.md INSTALLATION.md docs/MANUAL.md` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión 5528f8b19680.

## Fusión
work_revision: 5528f8b19680
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: omitida: Vía rápida sin señales; el diff de producción suma 26 líneas y quita 110, ningún archivo pasa de 1000 líneas (el mayor es install.sh, con 332) y `mem hcd impact --cycles` da 0 ciclos con cobertura completa
