# Optimizar detector de carreras en CI y regla de perfilado/aislamiento en gitlab-release

ID: HCD-111
Tipo: technical
Carril: fast
Motivo: Mejora técnica acotada con evidencia medida de CI y sin decisiones abiertas interdependientes

## Intención
Reducir el cuello de botella del detector de carreras en Linux paralelizando sus tres paquetes bajo el agregador obligatorio existente, e incorporar en gitlab-release la regla de perfilar pruebas lentas, aislar fixtures del entorno del runner y validar mejoras de CI con múltiples mediciones.


## Alcance
Incluido: `.github/workflows/test.yml` (dividir `go-race` en `go-race-usecases`, `go-race-persistence` y `go-race-cli` bajo el agregador obligatorio `core`), `tests/contract/skill_sources_sync_test.go` (`TestReleaseCILinuxGate`), `infrastructure/templates/gitlab-release/SKILL.md` y `skills/gitlab-release/SKILL.md` (§0: perfilado de pruebas lentas, aislamiento de fixtures del runner y validación con múltiples mediciones), y `tests/contract/gitlab_release_skill_test.go` (`TestGitlabReleaseSkillProtocol`).
Excluido: optimización de `application/usecases` en Windows (requiere perfilado previo en runner Windows con `go test -json`), cambios en los nombres de checks requeridos por `main` o umbrales de cobertura, y releases/tags.

## ¿Qué pasa si no lo hacemos?
El detector de carreras en Linux sigue ejecutando tres paquetes pesados en serie/compartiendo 2 vCPUs dentro de un solo job (~6 min, `cli` 321 s, `persistence` 302 s, `usecases` 222 s en run 49705837032), y la skill `gitlab-release` queda sin la lección demostrada en `pi-gomemory#54`: optimizar CI solo paralelizando ignora pruebas lentas por fixtures contaminados por el runner y conclusiones prematuras tras una sola ejecución.

## Alternativa más barata
Actualizar únicamente `infrastructure/templates/gitlab-release/SKILL.md` y `skills/gitlab-release/SKILL.md` sin dividir `go-race` en `.github/workflows/test.yml`; se descarta porque dividir `go-race` en tres jobs bajo el agregador existente (establecido en HCD-104) es un cambio pequeño, reversible y probado por contrato que reduce la ruta Linux sin alterar controles.

Normas vigentes: constitución `521cfe46f409`, playbook `fd576035ef3f`. Antecedente: HCD-104 (paralelismo Linux y regla de agregador estricto en `gitlab-release`).


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Dividir `go-race` en tres jobs paralelos (`go-race-usecases`, `go-race-persistence`, `go-race-cli`) en `.github/workflows/test.yml` bajo el agregador estricto `core` y actualizar `TestReleaseCILinuxGate` en `tests/contract/skill_sources_sync_test.go` → `go test ./tests/contract -run 'TestReleaseCI(Triggers|LinuxGate)' -count=1`
- [x] 2. Incorporar en §0 de `infrastructure/templates/gitlab-release/SKILL.md` y `skills/gitlab-release/SKILL.md` la regla de perfilar pruebas lentas, aislar fixtures del runner y validar mejoras de CI con múltiples mediciones, con guardas en `tests/contract/gitlab_release_skill_test.go` → `go test ./tests/contract -run 'TestGitlabRelease|TestSkillSourcesInSync' -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-15 22:26 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run 'TestReleaseCI(Triggers|LinuxGate)' -count=1` (salida 1)
      --- FAIL: TestReleaseCILinuxGate (0.09s)
          skill_sources_sync_test.go:173: falta en el check obligatorio: "    needs: [go-tests, go-race-usecases, go-race-persistence, go-race-cli, go-coverage]\n"
          skill_sources_sync_test.go:185: go-race-usecases no ejecuta su comprobación de forma independiente
          skill_sources_sync_test.go:188: el agregador no recibe el resultado de go-race-usecases
          skill_sources_sync_test.go:185: go-race-persistence no ejecuta su comprobación de forma independiente
          skill_sources_sync_test.go:188: el agregador no recibe el resultado de go-race-persistence
          skill_sources_sync_test.go:185: go-race-cli no ejecuta su comprobación de forma independiente
          skill_sources_sync_test.go:188: el agregador no recibe el resultado de go-race-cli
          --- FAIL: TestReleaseCILinuxGate/todos/success (0.01s)
              skill_sources_sync_test.go:214: resultado del agregador: exit status 1, salida: ::error::Linux: pruebas=success carreras= cobertura=success
      FAIL
      FAIL	mem/tests/contract	0.502s
      FAIL
- 2026-12-15 22:27 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run 'TestReleaseCI(Triggers|LinuxGate)' -count=1` (salida 0)
      ok  	mem/tests/contract	0.387s
- 2026-12-15 22:27 -05:00 · tarea 2 · rojo observado · caducada · `go test ./tests/contract -run 'TestGitlabRelease|TestSkillSourcesInSync' -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseSkillProtocol (1.65s)
          gitlab_release_skill_test.go:54: falta la consulta o salvaguarda "Perfila las pruebas lentas"
          gitlab_release_skill_test.go:54: falta la consulta o salvaguarda "hereda `PATH`, `HOME` o herramientas reales del runner"
          gitlab_release_skill_test.go:54: falta la consulta o salvaguarda "sin eliminar pruebas ni debilitar controles"
          gitlab_release_skill_test.go:54: falta la consulta o salvaguarda "varias mediciones en el mismo tipo de evento"
      FAIL
      FAIL	mem/tests/contract	5.756s
      FAIL
- 2026-12-15 22:28 -05:00 · tarea 2 · verde · caducada · `go test ./tests/contract -run 'TestGitlabRelease|TestSkillSourcesInSync' -count=1` (salida 0)
      ok  	mem/tests/contract	5.786s
- 2026-12-15 22:28 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run 'TestReleaseCI(Triggers|LinuxGate)' -count=1` (salida 0)
      ok  	mem/tests/contract	0.386s
- 2026-12-15 22:28 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run 'TestReleaseCI(Triggers|LinuxGate)' -count=1` (salida 0)
      ok  	mem/tests/contract	0.517s
- 2026-12-15 22:28 -05:00 · tarea 2 · verde · vigente · `go test ./tests/contract -run 'TestGitlabRelease|TestSkillSourcesInSync' -count=1` (salida 0)
      ok  	mem/tests/contract	5.782s

## Siguiente
Cerrada con aprobación sobre la revisión a1ba691ab62c.
