# Eliminar el CI duplicado de ramas de trabajo

ID: HCD-097
Tipo: technical
Carril: fast
Motivo: Vía rápida: se acota el alcance de push de test.yml y se documenta la espera canónica, sin cambiar suites, protección de main ni CI del SHA de release.

## Intención
Eliminar la ejecución duplicada de tests en pushes de ramas de trabajo, usar los checks obligatorios del PR para integrar y preservar la validación del SHA exacto de main antes de etiquetar.


## Alcance
Incluido: limitar los eventos de `test.yml` a `pull_request` y a `push` de la rama `main`. Mantener nombres, pasos y umbrales de los tres checks obligatorios. Alinear la fuente embebida de `gitlab-release`, su copia descargable y el runbook: validar los checks del PR vigente, exigir una validación adicional de push de rama solo cuando la política efectiva del repositorio la pida y no etiquetar sin el CI del SHA exacto que se va a publicar. Documentar la entrega local sin Git (Q1): ejecutar pruebas desde la carpeta de trabajo, identificar los archivos y resultados entregados y dejar commit, PR/MR y publicación a un mantenedor autorizado si aplica. HCD puede operar localmente sin Git, pero no detecta por huella cambios de código en ese modo; repetir las comprobaciones sobre lo que se entrega.

Excluido: editar la protección remota o `release.yml`, cambiar suites o umbrales, abrir un carril documental, introducir excepciones de CI, modificar el motor HCD o el repositorio `pi-gomemory`, instalar Git, crear una release o ejecutar commit, push o merge en esta sesión.

Normas aplicables: Constitución §§10, 17, 18 y 20 (pruebas, puertas de calidad, documentación y prohibición de desactivar controles); Playbook HCD §§7–9 (tareas, evidencia y cierre). Se conserva la validación de FR-025/FR-027 de la spec 037. Esta decisión reemplaza la espera obligatoria del push de rama de HCD-095 y las memorias 2500/2516 para gomemory. Conserva la protección estricta (2512), el CI de `main` antes del tag (2492), la preparación en el mismo PR y la confirmación del tag. Respeta HCD-089: `git init` es una sugerencia, no un requisito para trabajar localmente ni una operación automática.

## ¿Qué pasa si no lo hacemos?
Cada actualización del PR repite la suite por el push a la rama y por el evento del PR. El PR #22, solo de documentación, tardó 9m34s por PR y 12m04s por push en su última revisión; el protocolo exigía esperar ambos. También confunde el trabajo local sin Git con la publicación desde un repositorio con CI (evidencia de GitHub Actions y memoria 2532).

## Alternativa más barata
Cambiar la guía para esperar solo al PR ahorra la espera por el run más lento, pero el runner de la rama sigue ejecutando toda la suite. El filtro de `push` elimina esa ejecución sin quitar ninguna prueba de los eventos que validan la integración y la publicación.


## Aclaraciones
- [x] Q1. ¿HCD-097 debe documentar la entrega local sin Git (sin cambiar el motor) o mantener ese caso para otra unidad? → Documentarlo en HCD-097

## Checklist
- [x] 1. Restringir el `push` de `test.yml` a `main` sin alterar `pull_request` → `go test ./tests/contract -run '^TestReleaseCITriggers$' -count=1` comprueba el bloque de eventos y los nombres de los tres checks obligatorios; no depende de Git.
- [x] 2. Actualizar la skill `gitlab-release` y su copia idéntica con la política de CI y la entrega local sin Git → `go test ./tests/contract -run '^(TestGitlabReleaseSkillFuentes|TestGitlabReleaseUnSoloPR)$/^(skill)$' -count=1` comprueba el orden de la guía, el tramo sin Git y la identidad de ambas copias.
- [x] 3. Alinear el runbook de gomemory con los checks obligatorios del PR y el CI exacto de `main` → `go test ./tests/contract -run '^(TestGitlabReleaseRunbook|TestGitlabReleaseUnSoloPR)$/^(runbook)$' -count=1` comprueba que no se espera el push de rama y que se conserva el SHA del merge antes del tag.
- [x] 4. Ejecutar la regresión Go sobre el cambio completo → `go vet ./... && GOMEMORY_HOOK_BUDGET_MS=2000 go test -race ./... -count=1`; sin rojo propio por ser la regresión final. Los runners de GitHub se verificarán al abrir el PR en otra sesión con autorización de push.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-08 19:41 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestReleaseCITriggers$' -count=1` (salida 1)
      --- FAIL: TestReleaseCITriggers (0.00s)
          skill_sources_sync_test.go:141: test.yml events = "  push:\n    branches: [\"**\"]\n  pull_request:"; want PRs and pushes to main only: "  push:\n    branches: [main]\n  pull_request:"
      FAIL
      FAIL	mem/tests/contract	0.527s
      FAIL
- 2026-12-08 19:41 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestReleaseCITriggers$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.229s
- 2026-12-08 19:41 -05:00 · tarea 2 · rojo observado · caducada · `go test ./tests/contract -run '^(TestGitlabReleaseSkillFuentes|TestGitlabReleaseUnSoloPR)$/^(skill)$' -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseUnSoloPR (0.00s)
          --- FAIL: TestGitlabReleaseUnSoloPR/skill (0.00s)
              skill_sources_sync_test.go:182: falta este paso en el orden de publicación: "## Entrega local sin Git"
      FAIL
      FAIL	mem/tests/contract	0.228s
      FAIL
- 2026-12-08 19:42 -05:00 · tarea 2 · verde · caducada · `go test ./tests/contract -run '^(TestGitlabReleaseSkillFuentes|TestGitlabReleaseUnSoloPR)$/^(skill)$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.216s
- 2026-12-08 19:42 -05:00 · tarea 3 · rojo observado · caducada · `go test ./tests/contract -run '^(TestGitlabReleaseRunbook|TestGitlabReleaseUnSoloPR)$/^(runbook)$' -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseRunbook (0.00s)
          skill_sources_sync_test.go:101: instrucción incompatible: Identifica el CI del PR y del push de rama
      --- FAIL: TestGitlabReleaseUnSoloPR (0.00s)
          --- FAIL: TestGitlabReleaseUnSoloPR/runbook (0.00s)
              skill_sources_sync_test.go:182: falta este paso en el orden de publicación: "no ejecuta CI al empujar una rama de trabajo"
      FAIL
      FAIL	mem/tests/contract	0.225s
      FAIL
- 2026-12-08 19:42 -05:00 · tarea 3 · verde · vigente · `go test ./tests/contract -run '^(TestGitlabReleaseRunbook|TestGitlabReleaseUnSoloPR)$/^(runbook)$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.225s
- 2026-12-08 19:43 -05:00 · tarea 4 · verde · vigente · `go vet ./... && GOMEMORY_HOOK_BUDGET_MS=2000 go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	9.002s
      ok  	mem/adapters/secondary/hostbind	1.325s
      ok  	mem/adapters/secondary/i18n	1.182s
      ok  	mem/adapters/secondary/launcher	1.601s
      ok  	mem/adapters/secondary/persistence	158.940s
      ok  	mem/adapters/secondary/release	1.703s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.275s
      ok  	mem/adapters/secondary/speckit	1.188s
      ok  	mem/adapters/secondary/tokens	1.173s
      ok  	mem/adapters/secondary/usage	1.180s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	151.691s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.710s
      ok  	mem/domain/i18n	1.176s
      ok  	mem/infrastructure	11.044s
      ok  	mem/tests/contract	139.705s
      ok  	mem/tests/integration	195.543s
      ?   	mem/version	[no test files]
- 2026-12-08 19:46 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestReleaseCITriggers$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.386s
- 2026-12-08 19:46 -05:00 · tarea 2 · verde · vigente · `go test ./tests/contract -run '^(TestGitlabReleaseSkillFuentes|TestGitlabReleaseUnSoloPR)$/^(skill)$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.221s

## Siguiente
Cerrada con aprobación sobre la revisión bff4bf198b99.
