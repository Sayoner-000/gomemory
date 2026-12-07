# La ceremonia HCD sugiere rama de trabajo y commit/push

ID: HCD-089
Tipo: technical
Carril: fast
Motivo: Decisiones ya resueltas por la persona: solo sugerir (sin escribir en git), ramas protegidas configurables por proyecto, git init cuando no hay git

## Intención
Que al iniciar e implementar una unidad en una rama protegida (configurable por proyecto, por defecto main/master/develop) o sin git, el motor sugiera crear la rama <prefijo>/HCD-NNN-<slug> (prefijo por tipo: feature/evolution→feature/, fix→bugfix/, technical→chore/) o git init con commit inicial, y al cerrar sugiera commit Conventional, push y PR; el motor nunca ejecuta git de escritura


## Alcance
Incluido: (1) rama sugerida derivada de la unidad, `<prefijo>/HCD-NNN-<slug>`, con prefijo por tipo (`feature` y `evolution` → `feature/`, `fix` → `bugfix/`, `technical` → `chore/`); (2) lectura de git de solo lectura en el workspace HCD (`adapters/secondary/hcdfiles/workspace.go`): rama actual, si hay repositorio y si hay cambios sin guardar; (3) ramas protegidas configurables por proyecto en `settings.json` (`mem settings --protected-branches=…`), por defecto `main`, `master` y `develop`; (4) aviso en la vista de la unidad (`warnings` de `mem hcd show/start`) mientras esté activa en una rama protegida, con el comando exacto para crear la rama y, si hay cambios sin guardar, la advertencia de guardarlos o apartarlos antes; (5) sin git, el aviso «el proyecto no usa git…» propone `git init` y un commit inicial antes de tocar código; (6) aviso único y no bloqueante en el hook pre-edición cuando se edita código con unidad activa en rama protegida; (7) al cerrar (`mem hcd close`), sugerencia de commit Conventional del código y de `hcd/` (`<tipo>(hcd): HCD-NNN <título>`), push de la rama y PR con la skill `gitlab-release`; (8) skills `hcd`, `hcd-implement` y `hcd-close` con el paso de proponer la rama y el commit a la persona; (9) CHANGELOG.

Excluido: (1) ejecutar git de escritura desde el motor (crear ramas, commit, push, init): solo sugiere, el agente propone y la persona confirma; (2) copias de seguridad del código fuera de git; (3) bloquear avances de la ceremonia por la rama: los avisos nunca bloquean; (4) ramas `release/`, `hotfix/` y `docs/`, que ningún tipo de unidad deriva; (5) commit y release de esta unidad.

## ¿Qué pasa si no lo hacemos?
Las unidades se implementan directamente en `main` (o sin repositorio): no hay punto de retorno si el cambio sale mal, el trabajo de varias unidades se mezcla en la misma rama y el cierre no recuerda llevar el código y el documento `hcd/` al commit, push y PR. Sin git, el código no tiene ninguna copia previa al cambio.

## Alternativa más barata
Solo añadir el paso a las skills (`hcd`, `hcd-close`) sin tocar el motor. Es más barata pero depende de que el agente lea la skill, no detecta la rama real, no es configurable por proyecto y no llega a Codex/OpenCode sin hooks. Se descarta como solución única; las skills se actualizan igualmente como complemento.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Añadir en `domain` la rama sugerida por unidad (`<prefijo>/HCD-NNN-<slug>`, prefijo por tipo) y la detección de rama protegida → `go test ./domain -run '^TestHCD089'`
- [x] 2. Añadir `protected_branches` a los ajustes del proyecto con valor por defecto `main, master, develop` y la opción `mem settings --protected-branches` → `go test ./adapters/secondary/persistence ./adapters/primary/cli -run '^TestHCD089'`
- [x] 3. Añadir al workspace HCD la lectura de solo lectura del estado git (rama, repositorio, cambios sin guardar) → `go test ./adapters/secondary/hcdfiles -run '^TestHCD089'`
- [x] 4. Añadir en `mem hcd show/start` el aviso de rama protegida con el comando `git switch -c …` y la advertencia de cambios sin guardar → `go test ./application/usecases -run '^TestHCD089Show'`
- [x] 5. Sustituir el aviso «sin git» por la propuesta de `git init` y commit inicial → `go test ./application/usecases -run '^TestHCD089NoGit'`
- [x] 6. Añadir al cierre la sugerencia de commit Conventional, push y PR → `go test ./application/usecases -run '^TestHCD089Close'`
- [x] 7. Añadir el aviso único del hook pre-edición con unidad activa en rama protegida, leyendo `.git/HEAD` sin lanzar git → `go test ./adapters/primary/cli -run '^TestHCD089Hook'`
- [x] 8. Añadir el paso de rama y commit a las skills `hcd`, `hcd-implement` y `hcd-close` → `go test ./adapters/primary/setup -run '^TestHCD089'`
- [x] 9. Comprobar con el binario real `mem hcd start` en un repo temporal en `main` y en una carpeta sin git → el aviso aparece en la salida
- [x] 10. Registrar el cambio en CHANGELOG → `grep -q 'HCD-089' CHANGELOG.md`
- [x] 11. Regresión completa → `go vet ./... && go test ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 14:38 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run '^TestHCD089'` (salida 1)
      # mem/domain [mem/domain.test]
      domain/hcd_branch_test.go:17:13: undefined: SuggestedBranch
      domain/hcd_branch_test.go:21:12: undefined: SuggestedBranch
      domain/hcd_branch_test.go:27:6: undefined: IsProtectedBranch
      domain/hcd_branch_test.go:30:5: undefined: IsProtectedBranch
      domain/hcd_branch_test.go:34:6: undefined: IsProtectedBranch
      domain/hcd_branch_test.go:37:5: undefined: IsProtectedBranch
      domain/hcd_branch_test.go:40:5: undefined: IsProtectedBranch
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-07 14:38 -05:00 · tarea 1 · verde · caducada · `go test ./domain -run '^TestHCD089'` (salida 0)
      ok  	mem/domain	0.403s
- 2026-12-07 14:38 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run '^TestHCD089'` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/cmd_settings_hcd089_test.go:41:27: repo.Read(tmp).ProtectedBranches undefined (type ports.SettingsData has no field or method ProtectedBranches)
      adapters/primary/cli/cmd_settings_hcd089_test.go:50:27: repo.Read(tmp).ProtectedBranches undefined (type ports.SettingsData has no field or method ProtectedBranches)
      ok  	mem/adapters/secondary/persistence	0.210s [no tests to run]
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-07 14:39 -05:00 · tarea 2 · falló · caducada · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run '^TestHCD089'` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/cmd_settings.go:75:13: settings.ProtectedBranches undefined (type ports.SettingsData has no field or method ProtectedBranches)
      adapters/primary/cli/cmd_settings.go:130:41: s.ProtectedBranches undefined (type ports.SettingsData has no field or method ProtectedBranches)
      adapters/primary/cli/cmd_settings_hcd089_test.go:41:27: repo.Read(tmp).ProtectedBranches undefined (type ports.SettingsData has no field or method ProtectedBranches)
      adapters/primary/cli/cmd_settings_hcd089_test.go:50:27: repo.Read(tmp).ProtectedBranches undefined (type ports.SettingsData has no field or method ProtectedBranches)
      ok  	mem/adapters/secondary/persistence	0.222s [no tests to run]
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-07 14:39 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run '^TestHCD089'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.191s [no tests to run]
      ok  	mem/adapters/primary/cli	0.332s
- 2026-12-07 14:39 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/hcdfiles -run '^TestHCD089'` (salida 1)
      # mem/adapters/secondary/hcdfiles [mem/adapters/secondary/hcdfiles.test]
      adapters/secondary/hcdfiles/workspace_hcd089_test.go:9:42: Workspace{…}.GitState undefined (type Workspace has no field or method GitState)
      adapters/secondary/hcdfiles/workspace_hcd089_test.go:24:16: ws.GitState undefined (type Workspace has no field or method GitState)
      adapters/secondary/hcdfiles/workspace_hcd089_test.go:34:16: ws.GitState undefined (type Workspace has no field or method GitState)
      adapters/secondary/hcdfiles/workspace_hcd089_test.go:39:16: ws.GitState undefined (type Workspace has no field or method GitState)
      adapters/secondary/hcdfiles/workspace_hcd089_test.go:44:16: ws.GitState undefined (type Workspace has no field or method GitState)
      adapters/secondary/hcdfiles/workspace_hcd089_test.go:52:35: Workspace{…}.GitState undefined (type Workspace has no field or method GitState)
      FAIL	mem/adapters/secondary/hcdfiles [build failed]
      FAIL
- 2026-12-07 14:40 -05:00 · tarea 3 · falló · caducada · `go test ./adapters/secondary/hcdfiles -run '^TestHCD089'` (salida 1)
      --- FAIL: TestHCD089GitStateRamaYCambios (0.11s)
          workspace_hcd089_test.go:20: git [checkout -qb main]: exit status 128
              fatal: a branch named 'main' already exists
      FAIL
      FAIL	mem/adapters/secondary/hcdfiles	0.368s
      FAIL
- 2026-12-07 14:40 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/hcdfiles -run '^TestHCD089'` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.476s
- 2026-12-07 14:40 -05:00 · tarea 4 · rojo observado · caducada · `go test ./application/usecases -run '^TestHCD089Show'` (salida 1)
      # mem/application/usecases_test [mem/application/usecases.test]
      application/usecases/hcd089_branch_test.go:53:9: env.uc.ConfigureBranches undefined (type *usecases.HCD has no field or method ConfigureBranches)
      FAIL	mem/application/usecases [build failed]
      FAIL
- 2026-12-07 14:41 -05:00 · tarea 4 · verde · caducada · `go test ./application/usecases -run '^TestHCD089Show'` (salida 0)
      ok  	mem/application/usecases	1.014s
- 2026-12-07 14:41 -05:00 · tarea 5 · rojo observado · caducada · `go test ./application/usecases -run '^TestHCD089NoGit'` (salida 1)
      --- FAIL: TestHCD089NoGitSuggestsInit (0.05s)
          hcd089_branch_test.go:78: sin git debe proponer git init y commit inicial: [el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden]
      FAIL
      FAIL	mem/application/usecases	0.228s
      FAIL
- 2026-12-07 14:41 -05:00 · tarea 5 · verde · caducada · `go test ./application/usecases -run '^TestHCD089NoGit'` (salida 0)
      ok  	mem/application/usecases	0.269s
- 2026-12-07 14:41 -05:00 · tarea 6 · rojo observado · caducada · `go test ./application/usecases -run '^TestHCD089Close'` (salida 1)
      --- FAIL: TestHCD089CloseSuggestsCommit (0.48s)
          hcd089_branch_test.go:104: el cierre debe sugerir "git commit -m \"chore(hcd): HCD-001 Ramas de trabajo\"": []
      FAIL
      FAIL	mem/application/usecases	0.684s
      FAIL
- 2026-12-07 14:41 -05:00 · tarea 6 · verde · caducada · `go test ./application/usecases -run '^TestHCD089Close'` (salida 0)
      ok  	mem/application/usecases	0.748s
- 2026-12-07 14:42 -05:00 · tarea 7 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD089Hook'` (salida 1)
      --- FAIL: TestHCD089HookWarnsProtectedBranch (0.00s)
          hook_expand_hcd089_test.go:32: editar código con unidad activa en main debe avisar: {stdout:{} stderr: exitCode:0}
      --- FAIL: TestHCD089HookWorktreeGitdir (0.00s)
          hook_expand_hcd089_test.go:81: un worktree en develop debe avisar: {stdout:{} stderr: exitCode:0}
      FAIL
      FAIL	mem/adapters/primary/cli	0.304s
      FAIL
- 2026-12-07 14:42 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD089Hook'` (salida 0)
      ok  	mem/adapters/primary/cli	0.286s
- 2026-12-07 14:42 -05:00 · tarea 8 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestHCD089'` (salida 1)
      --- FAIL: TestHCD089SkillsProposeBranchAndCommit (0.00s)
          hcd_skills_hcd089_test.go:25: hcd/SKILL.md no menciona "git switch -c"
          hcd_skills_hcd089_test.go:25: hcd/SKILL.md no menciona "warnings"
          hcd_skills_hcd089_test.go:25: hcd/SKILL.md no menciona "confirm"
          hcd_skills_hcd089_test.go:25: hcd-implement/SKILL.md no menciona "rama protegida"
          hcd_skills_hcd089_test.go:25: hcd-implement/SKILL.md no menciona "warnings"
          hcd_skills_hcd089_test.go:25: hcd-close/SKILL.md no menciona "git push"
          hcd_skills_hcd089_test.go:25: hcd-close/SKILL.md no menciona "gitlab-release"
      FAIL
      FAIL	mem/adapters/primary/setup	0.183s
      FAIL
- 2026-12-07 14:43 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD089'` (salida 0)
      ok  	mem/adapters/primary/setup	0.202s
- 2026-12-07 14:43 -05:00 · tarea 9 · verde · caducada · `bash scripts/hcd089_smoke.sh` (salida 0)
      "warnings":["estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c bugfix/HCD-001-prueba-real`"]
      main con protected_branches=trunk: sin aviso de rama
      "warnings":["el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden. Antes de tocar código, propón a la persona crear un punto de retorno: `git init && git add -A && git commit -m \"chore: estado inicial\"`"]
      OK
- 2026-12-07 14:43 -05:00 · tarea 10 · verde · vigente · `grep -q 'HCD-089' CHANGELOG.md` (salida 0)
- 2026-12-07 14:43 -05:00 · tarea 11 · verde · vigente · `go vet ./... && go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.073s
      ok  	mem/adapters/secondary/hostbind	0.308s
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	0.614s
      ok  	mem/adapters/secondary/persistence	28.005s
      ok  	mem/adapters/secondary/release	0.577s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.207s
      ok  	mem/adapters/secondary/speckit	0.141s
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	0.135s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	52.867s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.276s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	1.470s
      ok  	mem/tests/contract	87.169s
      ok  	mem/tests/integration	47.382s
      ?   	mem/version	[no test files]
- 2026-12-07 14:45 -05:00 · tarea 1 · verde · vigente · `go test ./domain -run '^TestHCD089'` (salida 0)
      ok  	mem/domain	0.287s
- 2026-12-07 14:45 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run '^TestHCD089'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.300s [no tests to run]
      ok  	mem/adapters/primary/cli	0.379s
- 2026-12-07 14:45 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/hcdfiles -run '^TestHCD089'` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.706s
- 2026-12-07 14:45 -05:00 · tarea 4 · verde · vigente · `go test ./application/usecases -run '^TestHCD089Show'` (salida 0)
      ok  	mem/application/usecases	0.681s
- 2026-12-07 14:45 -05:00 · tarea 5 · verde · vigente · `go test ./application/usecases -run '^TestHCD089NoGit'` (salida 0)
      ok  	mem/application/usecases	0.436s
- 2026-12-07 14:45 -05:00 · tarea 6 · verde · vigente · `go test ./application/usecases -run '^TestHCD089Close'` (salida 0)
      ok  	mem/application/usecases	0.806s
- 2026-12-07 14:45 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD089Hook'` (salida 0)
      ok  	mem/adapters/primary/cli	(cached)
- 2026-12-07 14:45 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/primary/setup -run '^TestHCD089'` (salida 0)
      ok  	mem/adapters/primary/setup	(cached)
- 2026-12-07 14:45 -05:00 · tarea 9 · verde · vigente · `bash scripts/hcd089_smoke.sh` (salida 0)
      "warnings":["estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c bugfix/HCD-001-prueba-real`"]
      main con protected_branches=trunk: sin aviso de rama
      "warnings":["el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden. Antes de tocar código, propón a la persona crear un punto de retorno: `git init && git add -A && git commit -m \"chore: estado inicial\"`"]
      OK

## Siguiente
Cerrada con aprobación sobre la revisión caf06c3095bc.
