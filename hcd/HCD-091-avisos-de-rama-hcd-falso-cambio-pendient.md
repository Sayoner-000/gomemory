# Avisos de rama HCD: falso cambio pendiente al renombrar en hcd/ y aviso del hook fijo por sesión

ID: HCD-091
Tipo: fix
Carril: fast
Motivo: Dos fallos bajos (H-03, H-04) con reproducción y corrección acotadas, sin decisiones abiertas

## Intención
Que `GitState` no marque cambios pendientes cuando un renombrado ocurre dentro de `hcd/`, y que el aviso de rama protegida del hook pre-edición se emita una vez por rama y sesión, no una vez por sesión.

Origen: auditoría ACR + ADM 2026-12-07 sobre HCD-089 (`docs/audits/2026-12-07-acr-adm-project-hcd089.md`): H-03 y H-04, Baja, SOSPECHOSO. HCD-090 los dejó fuera de su alcance para esta unidad. No contradice decisiones anteriores: HCD-089 fijó «una vez por sesión» con una clave constante, y esta unidad la afina a «una vez por rama y sesión», que es lo que el texto del aviso (que nombra la rama) ya implica.

## Reproducción
1. H-03, comprobado en un repositorio temporal con git real: tras renombrar con `git mv` un documento dentro de la carpeta de la ceremonia (de a.md a zz-nuevo.md), `git status --porcelain -z --untracked-files=all` emite dos registros: el destino con su estado `R` y, a continuación, la ruta de origen sin el prefijo `XY `. `GitState` (`adapters/secondary/hcdfiles/workspace.go`) le recorta 3 caracteres al origen (queda /a.md), no reconoce `hcd/` y marca `Dirty=true`. `BranchWarning` añade entonces el consejo de `git stash` sin que haya cambios fuera de `hcd/`.
2. H-04: en `adapters/primary/cli/hook_expand.go` el aviso de rama protegida se reserva con la clave fija `hcd:protected-branch`. En una misma sesión, tras avisar en `main`, cambiar a otra rama protegida (`develop`) y editar código no emite ningún aviso, aunque el texto nombra la rama.

Comprobación de la reproducción: `go test ./adapters/secondary/hcdfiles ./adapters/primary/cli -run 'TestHCD091' -count=1` (rojo antes del cambio).

## Alcance
Incluido: en `GitState`, emparejar cada registro con estado `R` o `C` (en la columna X o Y) con el registro siguiente, que es su ruta de origen, y marcar `Dirty` si cualquiera de las dos rutas está fuera de `hcd/` (un renombrado entre dos rutas de la carpeta de la ceremonia no cuenta; uno entre rutas de código, o que entra o sale de esa carpeta, sí). En el hook, la clave del aviso de rama protegida pasa a ser `hcd:protected-branch:` seguido de los 16 primeros hexadecimales del SHA-256 de la rama: el nombre de la rama no se escribe en el archivo de estado de la sesión y la clave sigue cumpliendo `expandEpisodeKeyRe`, que se amplía con esa forma (una línea que no la cumple hace que `episodeHasKey` dé por emitidas todas las claves y silenciaría todos los avisos de la sesión). Pruebas en `adapters/secondary/hcdfiles/workspace_hcd091_test.go` (git real en un repositorio temporal) y `adapters/primary/cli/hook_expand_hcd091_test.go`. Ajuste de las frases de `docs/ARQUITECTURA.md` que describen la lectura de `status` y la clave `hcd:protected-branch`, y de la fila del aviso del hook en la tabla de `docs/MANUAL.md` («una vez por rama y sesión»).

Excluido: otros consumidores de `git status` o de `--porcelain` (por ejemplo `Fingerprint`, que usa `ls-files` y `diff --name-only`); cambiar el texto de los avisos; repetir el aviso en la misma rama dentro de la sesión; las sospechas heredadas (residuo físico FTS5 y `ctx` del historial).

Normas aplicables: Constitución §10 (pruebas) y §18 (artefacto HCD); Playbook HCD-DEF-01, HCD-TDD-01 y HCD-EVIDENCE-01.

## ¿Qué pasa si no lo hacemos?
Al renombrar o mover documentos de unidades (`mem hcd rename` lo hace en cada cambio de título) en una rama protegida, la ceremonia pide apartar con `git stash` cambios que no existen; el agente puede proponer un `git stash` que solo aparta el renombrado. Y quien cambia de rama protegida dentro de una sesión no recibe el aviso de la rama nueva.

## Alternativa más barata
Para H-03, dejar de mirar los renombrados (`--no-renames`): git emitiría un borrado y un alta como registros simples y bastaría el bucle actual. Es igual de barato; se elige emparejar los registros porque corrige el lector del formato que git documenta para `-z` en lugar de depender de una opción que cambia la salida, y la ruta de origen del renombrado sigue contando cuando sale de `hcd/`. Para H-04 no hay alternativa más barata que cambiar la clave.

## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->

## Checklist
- [x] 1. La reproducción ya no falla → `go test ./adapters/secondary/hcdfiles ./adapters/primary/cli -run 'TestHCD091' -count=1`
- [x] 2. Emparejar en `GitState` los registros `R`/`C` con su ruta de origen → `go test ./adapters/secondary/hcdfiles -run '^TestHCD091GitStateRenombrados$' -count=1`
- [x] 3. Derivar la clave del aviso de rama protegida del hash de la rama y admitirla en `expandEpisodeKeyRe` → `go test ./adapters/primary/cli -run '^TestHCD091HookAvisoPorRama$' -count=1`
- [x] 4. Describir la clave por rama en `docs/ARQUITECTURA.md` y `docs/MANUAL.md` → `grep -q 'hcd:protected-branch:<hash>' docs/ARQUITECTURA.md && grep -q 'una vez por rama y sesión' docs/MANUAL.md`
- [x] 5. Pasar la regresión completa → `go build ./... && go vet ./... && go test -race ./... -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 15:53 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/secondary/hcdfiles ./adapters/primary/cli -run 'TestHCD091' -count=1` (salida 1)
      --- FAIL: TestHCD091GitStateRenombrados (0.76s)
          --- FAIL: TestHCD091GitStateRenombrados/dentro_de_hcd (0.21s)
              workspace_hcd091_test.go:34: hcd/HCD-001-a.md → hcd/HCD-001-zz-nuevo.md: Dirty=true, want false
          --- FAIL: TestHCD091GitStateRenombrados/de_hcd_a_código (0.11s)
              workspace_hcd091_test.go:28: git [mv hcd/HCD-001-a.md src/a.md]: exit status 128
                  fatal: renaming 'hcd/HCD-001-a.md' failed: No such file or directory
          --- FAIL: TestHCD091GitStateRenombrados/de_código_a_hcd (0.11s)
              workspace_hcd091_test.go:28: git [mv src/main.go hcd/main.go]: exit status 128
                  fatal: renaming 'src/main.go' failed: No such file or directory
          --- FAIL: TestHCD091GitStateRenombrados/origen_corto (0.15s)
              workspace_hcd091_test.go:34: hcd/b → hcd/HCD-002-b.md: Dirty=true, want false
      FAIL
      FAIL	mem/adapters/secondary/hcdfiles	1.336s
      --- FAIL: TestHCD091HookAvisoPorRama (0.00s)
          hook_expand_hcd091_test.go:25: al pasar a develop en la misma sesión debe avisar de develop: {}
      FAIL
      FAIL	mem/adapters/primary/cli	0.301s
      FAIL
- 2026-12-07 15:53 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/hcdfiles -run '^TestHCD091GitStateRenombrados$' -count=1` (salida 1)
      --- FAIL: TestHCD091GitStateRenombrados (0.73s)
          --- FAIL: TestHCD091GitStateRenombrados/dentro_de_hcd (0.15s)
              workspace_hcd091_test.go:39: hcd/HCD-001-a.md → hcd/HCD-001-zz-nuevo.md: Dirty=true, want false
          --- FAIL: TestHCD091GitStateRenombrados/origen_corto (0.14s)
              workspace_hcd091_test.go:39: hcd/b → hcd/HCD-002-b.md: Dirty=true, want false
      FAIL
      FAIL	mem/adapters/secondary/hcdfiles	0.918s
      FAIL
- 2026-12-07 15:53 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/hcdfiles -run '^TestHCD091GitStateRenombrados$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.896s
- 2026-12-07 15:53 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD091HookAvisoPorRama$' -count=1` (salida 1)
      --- FAIL: TestHCD091HookAvisoPorRama (0.00s)
          hook_expand_hcd091_test.go:25: al pasar a develop en la misma sesión debe avisar de develop: {}
      FAIL
      FAIL	mem/adapters/primary/cli	0.271s
      FAIL
- 2026-12-07 15:53 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD091HookAvisoPorRama$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.247s
- 2026-12-07 15:53 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/hcdfiles ./adapters/primary/cli -run 'TestHCD091' -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.805s
      ok  	mem/adapters/primary/cli	0.226s
- 2026-12-07 15:53 -05:00 · tarea 4 · rojo observado · caducada · `grep -q 'hcd:protected-branch:<hash>' docs/ARQUITECTURA.md` (salida 1)
- 2026-12-07 15:54 -05:00 · tarea 4 · verde · caducada · `grep -q 'hcd:protected-branch:<hash>' docs/ARQUITECTURA.md` (salida 0)
- 2026-12-07 15:54 -05:00 · tarea 4 · verde · caducada · `grep -q 'hcd:protected-branch:<hash>' docs/ARQUITECTURA.md && grep -q 'una vez por rama y sesión' docs/MANUAL.md` (salida 0)
- 2026-12-07 15:54 -05:00 · tarea 5 · verde · caducada · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.531s
      ok  	mem/adapters/secondary/hostbind	1.306s
      ok  	mem/adapters/secondary/i18n	1.151s
      ok  	mem/adapters/secondary/launcher	1.560s
      ok  	mem/adapters/secondary/persistence	162.583s
      ok  	mem/adapters/secondary/release	1.613s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.270s
      ok  	mem/adapters/secondary/speckit	1.179s
      ok  	mem/adapters/secondary/tokens	1.153s
      ok  	mem/adapters/secondary/usage	1.156s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	155.986s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.678s
      ok  	mem/domain/i18n	1.169s
      ok  	mem/infrastructure	10.587s
      ok  	mem/tests/contract	133.266s
      ok  	mem/tests/integration	195.615s
      ?   	mem/version	[no test files]
- 2026-12-07 15:58 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/hcdfiles ./adapters/primary/cli -run 'TestHCD091' -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.824s
      ok  	mem/adapters/primary/cli	0.264s
- 2026-12-07 15:58 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/hcdfiles -run '^TestHCD091GitStateRenombrados$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.815s
- 2026-12-07 15:58 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD091HookAvisoPorRama$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.258s
- 2026-12-07 15:58 -05:00 · tarea 4 · verde · caducada · `grep -q 'hcd:protected-branch:<hash>' docs/ARQUITECTURA.md && grep -q 'una vez por rama y sesión' docs/MANUAL.md` (salida 0)
- 2026-12-07 15:58 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/hcdfiles ./adapters/primary/cli -run 'TestHCD091' -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.831s
      ok  	mem/adapters/primary/cli	0.226s
- 2026-12-07 15:58 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/hcdfiles -run '^TestHCD091GitStateRenombrados$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.798s
- 2026-12-07 15:58 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD091HookAvisoPorRama$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.233s
- 2026-12-07 15:58 -05:00 · tarea 4 · verde · vigente · `grep -q 'hcd:protected-branch:<hash>' docs/ARQUITECTURA.md && grep -q 'una vez por rama y sesión' docs/MANUAL.md` (salida 0)
- 2026-12-07 15:58 -05:00 · tarea 5 · verde · vigente · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.225s
      ok  	mem/adapters/secondary/hostbind	1.248s
      ok  	mem/adapters/secondary/i18n	1.140s
      ok  	mem/adapters/secondary/launcher	1.584s
      ok  	mem/adapters/secondary/persistence	159.623s
      ok  	mem/adapters/secondary/release	1.614s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.205s
      ok  	mem/adapters/secondary/speckit	1.172s
      ok  	mem/adapters/secondary/tokens	1.150s
      ok  	mem/adapters/secondary/usage	1.166s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	152.586s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.707s
      ok  	mem/domain/i18n	1.137s
      ok  	mem/infrastructure	9.854s
      ok  	mem/tests/contract	145.644s
      ok  	mem/tests/integration	198.565s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión da7677b85aaf.
