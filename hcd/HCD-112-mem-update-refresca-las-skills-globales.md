# mem update refresca las skills globales gestionadas

ID: HCD-112
Tipo: fix
Carril: fast
Motivo: fix con reproducción clara (v2.74.2) y alcance decidido por la persona

## Intención
Que mem update deje al día las skills globales que gomemory ya instaló y siguen íntegras, sin crear copias nuevas ni tocar las editadas

## Reproducción
Con gomemory v2.74.1 instalado en alcance global (copias de `gitlab-release` con marca de procedencia íntegra en `~/.claude/skills`, `~/.codex/skills`, `~/.config/opencode/skills` y `~/.gemini/config/skills`), `mem update` a v2.74.2 terminó con «Integración del proyecto: refrescada», pero las cuatro copias siguieron con el texto y la marca de 2.74.1 (`cmp` contra `skills/gitlab-release/SKILL.md` distinto). Solo `mem setup-mcp --scope global --agents claude,codex,opencode,agy` las actualizó.

Causa: `CmdUpdate` refresca con `mem install <root>` en alcance proyecto. Ese camino reinstala las skills HCD y de expand en el HOME, pero las skills que solo instala `runGlobalScopeSetup` (`gitlab-release`, `adversarial-consensus-review`, `defensive-qa-audit`, `data-intensive-design`, `socratica`, `atomic-decomposition`, `constitution`) no se tocan.

Prueba roja: `mem install <proyecto> --yes` (alcance proyecto) sobre un HOME aislado con esas copias íntegras pero de contenido antiguo debe dejarlas iguales a la plantilla embebida y con marca de la versión actual.

## Alcance
Incluido: en el `install` de alcance proyecto (que `mem update` ejecuta con el binario nuevo, también cuando ya está al día), refrescar el `SKILL.md` y su marca de las siete skills de alcance global solo en los directorios de skills de agente donde ya existe una copia con marca íntegra (`SkillMarkIntact`) y contenido distinto de la plantilla. Informar las copias actualizadas y las conservadas por estar editadas o sin marca.
Excluido: crear copias en agentes o directorios donde no existan; tocar copias editadas, sin marca o enlazadas; re-registrar MCP, hooks o el agente splash; los envoltorios de comando de socratica; cambiar `mem setup-mcp --scope global`; el caso sin proyecto (`mem update` fuera de un proyecto solo actualiza el binario).

## ¿Qué pasa si no lo hacemos?
Cada release que cambie una de esas skills deja a los usuarios con la versión anterior tras `mem update`, aunque el binario diga la nueva. Pasó con v2.74.2: los agentes seguían proponiendo `glab`. El usuario tiene que saber que debe lanzar `mem setup-mcp --scope global` a mano.

## Alternativa más barata
Documentar que tras `mem update` hay que ejecutar `mem setup-mcp --scope global --agents …`. Es más barata, pero depende de que el usuario lo recuerde y además re-registra MCP y hooks. La persona eligió el refresco automático limitado a copias íntegras.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla: `mem install` de proyecto refresca las copias íntegras antiguas, conserva las editadas y no crea copias nuevas → `go test ./tests/contract -run '^TestInstallProyectoRefrescaSkillsGlobalesGestionadas$' -count=1`
- [x] 2. Añadir `setup.RefreshManagedGlobalSkills` con sus casos límite (enlace simbólico, sin marca, contenido ya al día que solo repara la marca) → `go test ./adapters/primary/setup -run '^TestRefreshManagedGlobalSkills' -count=1`
- [x] 3. Regresión completa sin rojo (suite final) → `go vet ./... && go test ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-17 20:27 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestInstallProyectoRefrescaSkillsGlobalesGestionadas$' -count=1` (salida 1)
                 Para poner las de tu equipo:  mem docs export rules -o reglas.md
                                               mem docs import rules reglas.md
              Resumen:
                ✓ Binario: global /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestInstallProyectoRefrescaSkillsGlobalesGestionadas4188998701/001/home/.local/bin/mem
                ✓ Memoria
                ✓ Registro del proyecto
                ✓ Memorias por defecto
                ✓ .gitignore
                ✓ Extensión Spec Kit
                ✓ Integración Codex
                ✓ Skills de expand
                ✓ Skills HCD
                ✓ Nivel de compresión
                ✓ Permisos del almacén
                ✓ Selección de agentes
      FAIL
      FAIL	mem/tests/contract	1.992s
      FAIL
- 2026-12-17 20:28 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestInstallProyectoRefrescaSkillsGlobalesGestionadas$' -count=1` (salida 0)
      ok  	mem/tests/contract	1.645s
- 2026-12-17 20:29 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestRefreshManagedGlobalSkills' -count=1` (salida 1)
      --- FAIL: TestRefreshManagedGlobalSkills (0.03s)
          --- FAIL: TestRefreshManagedGlobalSkills/SKILL.md_enlazado_se_conserva (0.00s)
              global_skills_refresh_test.go:96: /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestRefreshManagedGlobalSkillsSKILL.md_enlazado_se_conserva637071787/001/.claude/skills/gitlab-release/SKILL.md es un enlace simbólico: gomemory no escribe a través de él
          --- FAIL: TestRefreshManagedGlobalSkills/carpeta_de_skills_enlazada_se_conserva (0.01s)
              global_skills_refresh_test.go:99: Updated = [/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestRefreshManagedGlobalSkillscarpeta_de_skills_enlazada_se_con2764701730/001/.claude/skills/gitlab-release/SKILL.md]
              global_skills_refresh_test.go:102: Kept = []
              global_skills_refresh_test.go:105: SKILL.md = "versión nueva\n", quiero "versión antigua\n"
              global_skills_refresh_test.go:113: marca = "{\"schema\":1,\"skill\":\"gitlab-release\",\"mem_version\":\"2.74.2\",\"sha256\":\"939c367af8bfebdf32939e568c348838be4e1d3a2f1d3a4f611eb4f5e1cfe856\"}\n", quiero "{\"schema\":1,\"skill\":\"gitlab-release\",\"mem_version\":\"0.0.1\",\"sha256\":\"5e9631aea1492ba8330b8dad85b08abcf94758212c3122d5481c925c95d7284e\"}\n"
      FAIL
      FAIL	mem/adapters/primary/setup	0.206s
      FAIL
- 2026-12-17 20:29 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestRefreshManagedGlobalSkills' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.196s
- 2026-12-17 20:29 -05:00 · tarea 3 · verde · caducada · `go vet ./... && go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	11.058s
      ok  	mem/adapters/secondary/hostbind	0.342s
      ok  	mem/adapters/secondary/i18n	0.136s
      ok  	mem/adapters/secondary/launcher	0.517s
      ok  	mem/adapters/secondary/persistence	29.704s
      ok  	mem/adapters/secondary/release	0.562s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.180s
      ok  	mem/adapters/secondary/speckit	0.135s
      ok  	mem/adapters/secondary/tokens	0.123s
      ok  	mem/adapters/secondary/usage	0.117s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	(cached)
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.275s
      ok  	mem/domain/i18n	0.118s
      ok  	mem/infrastructure	2.053s
      ok  	mem/tests/contract	109.021s
      ok  	mem/tests/integration	58.944s
      ?   	mem/version	[no test files]
- 2026-12-17 20:31 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestInstallProyectoRefrescaSkillsGlobalesGestionadas$' -count=1` (salida 0)
      ok  	mem/tests/contract	1.571s
- 2026-12-17 20:31 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestRefreshManagedGlobalSkills' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.172s
- 2026-12-17 20:31 -05:00 · tarea 3 · verde · caducada · `go vet ./... && go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	(cached)
      ok  	mem/adapters/secondary/persistence	(cached)
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	(cached)
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	(cached)
      ok  	mem/tests/contract	107.401s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
- 2026-12-17 20:33 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestInstallProyectoRefrescaSkillsGlobalesGestionadas$' -count=1` (salida 0)
      ok  	mem/tests/contract	1.721s
- 2026-12-17 20:33 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/setup -run '^TestRefreshManagedGlobalSkills' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.164s
- 2026-12-17 20:33 -05:00 · tarea 3 · verde · vigente · `go vet ./... && go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	(cached)
      ok  	mem/adapters/secondary/persistence	(cached)
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	(cached)
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	(cached)
      ok  	mem/tests/contract	106.043s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 21c0720e5f77.
