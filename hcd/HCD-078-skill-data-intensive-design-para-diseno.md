# Skill data-intensive-design para diseño de sistemas de datos

ID: HCD-078
Tipo: feature
Carril: fast
Motivo: Vía rápida decidida por la persona: skill nueva por canal existente, sin decisiones abiertas

## Intención
Publicar la skill data-intensive-design (método propio de diseño y revisión de sistemas de datos, redactado desde cero) como plantilla embebida y copia descargable idénticas, e instalarla en los agentes por el canal de InstallAgentSkill como defensive-qa-audit


## Alcance
Incluido: `infrastructure/templates/data-intensive-design/SKILL.md` (canónica, embebida) y `skills/data-intensive-design/SKILL.md` (descargable), idénticas byte a byte (`tests/contract/skill_sources_sync_test.go`, `TestSkillsEmbebidas_FrontmatterYCopiaDescargable`); `InstallDataIntensiveDesignSkill` en `adapters/primary/setup/agent_skills_setup.go` con el patrón de `InstallDefensiveQASkill`, invocada desde `runGlobalScopeSetup` en `adapters/primary/cli/cmd_mcp_setup.go`; su retirada en la desinstalación de sistema (`globalSkillNames` en `adapters/primary/setup/global_artifacts.go`); entrada de CHANGELOG.
Excluido: el router de expand (`domain/expand.go`) — decisión de la persona: sin fase 2; redactar la skill (la entrega la pestaña inbound ya validada con splash); cualquier referencia, cita o texto de obras de terceros (la skill es redacción propia, sin rastro de fuentes); commit y release.

## ¿Qué pasa si no lo hacemos?
Los agentes diseñan y revisan almacenamiento, replicación, concurrencia y versionado de esquemas sin un método común; los hallazgos sobre SQLite de gomemory o el version skew mem ↔ pi-gomemory dependen del recuerdo del modelo y no de un marco citable.

## Alternativa más barata
Publicar solo `skills/` como descarga manual. Se descarta: sin plantilla embebida `mem setup-mcp --scope global` no la instala, pi-gomemory la marcaría con SkillRepoDrift (HCD-073 prioriza la copia de mem) y las dos fuentes divergirían sin test que lo detecte.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Añadir el test de instalación y la skill a la lista de frontmatter/copia descargable → `go test ./adapters/primary/setup -run 'TestInstallDataIntensiveDesignSkill|TestSkillsEmbebidas_FrontmatterYCopiaDescargable'` (rojo: no compila / falta la plantilla)
- [x] 2. Copiar el borrador validado a la plantilla canónica y a skills/ → `go test ./adapters/primary/setup -run '^TestSkillsEmbebidas_FrontmatterYCopiaDescargable$' && go test ./tests/contract -run '^TestSkillSourcesInSync$'`
- [x] 3. Registrar `InstallDataIntensiveDesignSkill` y llamarla en `runGlobalScopeSetup` → `go test ./adapters/primary/setup -run '^TestInstallDataIntensiveDesignSkill' && go build ./...`
- [x] 5. Retirar la skill en la desinstalación de sistema (`globalSkillNames`) → `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'`
- [x] 4. Regresión completa (sin rojo: es la suite) → `go build ./... && go vet ./... && go test -race ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-05 06:58 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/setup -run 'TestInstallDataIntensiveDesignSkill|TestSkillsEmbebidas_FrontmatterYCopiaDescargable'` (salida 1)
      # mem/adapters/primary/setup [mem/adapters/primary/setup.test]
      adapters/primary/setup/agent_skills_setup_test.go:319:19: undefined: InstallDataIntensiveDesignSkill
      adapters/primary/setup/agent_skills_setup_test.go:332:20: undefined: InstallDataIntensiveDesignSkill
      adapters/primary/setup/agent_skills_setup_test.go:335:20: undefined: InstallDataIntensiveDesignSkill
      adapters/primary/setup/agent_skills_setup_test.go:348:104: undefined: dataIntensiveDesignSkillName
      FAIL	mem/adapters/primary/setup [build failed]
      FAIL
- 2026-12-05 07:00 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/setup -run '^TestInstallDataIntensiveDesignSkill' && go build ./...` (salida 0)
      ok  	mem/adapters/primary/setup	0.377s
- 2026-12-05 07:08 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup -run 'TestInstallDataIntensiveDesignSkill|TestSkillsEmbebidas_FrontmatterYCopiaDescargable'` (salida 0)
      ok  	mem/adapters/primary/setup	0.696s
- 2026-12-05 07:08 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestSkillsEmbebidas_FrontmatterYCopiaDescargable$' && go test ./tests/contract -run '^TestSkillSourcesInSync$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.366s
      ok  	mem/tests/contract	0.468s
- 2026-12-05 07:08 -05:00 · tarea 4 · falló · caducada · `go build ./... && go vet ./... && go test -race ./...` (salida 1)
        ○ .claude/settings.json: no encontrado
        ○ .claude/settings.json: sin permisos de gomemory
        ○ opencode.json: sin permisos de gomemory
        ○ envoltorios nativos: no encontrados
      Resumen:
        ✓ Integración de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition673703857/003
        ✓ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition673703857/003/mem (copia v2.64.0)
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ Memoria 1 eliminada
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) de el proyecto "001-fbd6a26c0a6275e4".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) por garbage collection de el proyecto "001-fbd6a26c0a6275e4".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      FAIL
      FAIL	mem/tests/contract	149.936s
      ok  	mem/tests/integration	187.072s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-05 07:14 -05:00 · tarea 5 · rojo observado · caducada · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 1)
      --- FAIL: TestUninstall_SistemaSinRastros (2.29s)
          lifecycle_uninstall_test.go:163: quedan rastros de gomemory en HOME: [/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros170573877/001/home/.claude/skills/data-intensive-design/SKILL.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros170573877/001/home/.codex/skills/data-intensive-design/SKILL.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros170573877/001/home/.config/opencode/skills/data-intensive-design/SKILL.md]
      FAIL
      FAIL	mem/tests/contract	2.777s
      FAIL
- 2026-12-05 07:14 -05:00 · tarea 5 · verde · caducada · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 0)
      ok  	mem/tests/contract	2.515s
- 2026-12-05 07:14 -05:00 · tarea 4 · verde · caducada · `go build ./... && go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/tests/contract	132.414s
      ok  	mem/tests/integration	160.998s
      ?   	mem/version	[no test files]
- 2026-12-05 07:17 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup -run 'TestInstallDataIntensiveDesignSkill|TestSkillsEmbebidas_FrontmatterYCopiaDescargable'` (salida 0)
      ok  	mem/adapters/primary/setup	0.411s
- 2026-12-05 07:17 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestSkillsEmbebidas_FrontmatterYCopiaDescargable$' && go test ./tests/contract -run '^TestSkillSourcesInSync$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.375s
      ok  	mem/tests/contract	0.528s
- 2026-12-05 07:17 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/setup -run '^TestInstallDataIntensiveDesignSkill' && go build ./...` (salida 0)
      ok  	mem/adapters/primary/setup	0.370s
- 2026-12-05 07:25 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/setup -run 'TestInstallDataIntensiveDesignSkill|TestSkillsEmbebidas_FrontmatterYCopiaDescargable'` (salida 0)
      ok  	mem/adapters/primary/setup	(cached)
- 2026-12-05 07:25 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/setup -run '^TestSkillsEmbebidas_FrontmatterYCopiaDescargable$' && go test ./tests/contract -run '^TestSkillSourcesInSync$'` (salida 0)
      ok  	mem/adapters/primary/setup	(cached)
      ok  	mem/tests/contract	(cached)
- 2026-12-05 07:25 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/setup -run '^TestInstallDataIntensiveDesignSkill' && go build ./...` (salida 0)
      ok  	mem/adapters/primary/setup	(cached)
- 2026-12-05 07:25 -05:00 · tarea 5 · verde · vigente · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 0)
      ok  	mem/tests/contract	(cached)
- 2026-12-05 07:25 -05:00 · tarea 4 · verde · vigente · `go build ./... && go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/infrastructure	3.704s
      ok  	mem/tests/contract	127.223s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 79a22b82162e.
