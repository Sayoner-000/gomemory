# mem uninstall no retira las skills hcd

ID: HCD-080
Tipo: fix
Carril: fast
Motivo: Vía rápida: fallo previo con causa raíz y reproducción conocidas (memoria 2372), decidido por la persona como unidad aparte de HCD-079

## Intención
Que mem uninstall de sistema retire las 10 skills hcd* de los agentes y sus 10 comandos de OpenCode, igual que el resto de artefactos de usuario que instala gomemory

## Reproducción
Detectado en HCD-079 (memoria 2372). `globalSkillNames` (`adapters/primary/setup/global_artifacts.go`) no incluye las skills de `hcdSkillNames` (`adapters/primary/cli/cmd_mcp_setup.go`), y `GlobalGeneratedArtifacts` tampoco enumera los comandos `~/.config/opencode/commands/hcd*.md` que escribe `InstallHCDSkills`. `mem uninstall --all` deja 30 carpetas de skills (Claude, Codex, OpenCode) más las de agy y 10 comandos de OpenCode. `TestUninstall_SistemaSinRastros` no lo veía: busca «gomemory» en el contenido y esos archivos no lo contienen; desde HCD-079 filtra las marcas `hcd*` con un comentario. Reproducción: quitar ese filtro y exigir que no queden comandos `hcd*.md` → rojo.

## Alcance
Incluido: mover la lista de skills HCD a `adapters/primary/setup/hcd_skills_setup.go` como `HCDSkillNames` (fuente única, `cmd_mcp_setup.go` la usa); añadirla a `globalSkillNames`; añadir a `GlobalGeneratedArtifacts` los comandos `commands/<hcd>.md` de OpenCode; quitar el filtro de `tests/contract/lifecycle_uninstall_test.go` y comprobar también los comandos; CHANGELOG.
Excluido: cambiar qué skills HCD se instalan o su contenido; la desinstalación de ámbito de proyecto; commit y release.

## ¿Qué pasa si no lo hacemos?
Desinstalar gomemory deja 40 skills y 10 comandos HCD en los agentes de la persona, que siguen apareciendo y apuntando a un `mem` que ya no está; `mem uninstall` promete «cero rastros» (SC-003) y no lo cumple.

## Alternativa más barata
Añadir los diez nombres a mano a `globalSkillNames`. Se descarta: duplicaría la lista de `cmd_mcp_setup.go` y volvería a divergir con la siguiente skill HCD, que es justo cómo nació este fallo.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla: `mem uninstall` no deja skills ni comandos HCD (`tests/contract/lifecycle_uninstall_test.go`) → `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'`
- [x] 2. `GlobalGeneratedArtifacts` enumera las skills y los comandos HCD (`adapters/primary/setup/global_artifacts.go`; sin rojo propio: el test unitario se escribió después del cambio, cuyo rojo quedó observado en la tarea 1) → `go test ./adapters/primary/setup -run '^TestGlobalGeneratedArtifacts_IncluyeHCD$'`
- [x] 3. CHANGELOG y regresión completa (`CHANGELOG.md`; sin rojo: es la suite) → `go build ./... && go vet ./... && go test -race ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-05 08:09 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 1)
      ent/.gomemory-skill.json /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/skills/hcd-slice/.gomemory-skill.json /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/skills/hcd-tasks/.gomemory-skill.json /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/skills/hcd-verify/.gomemory-skill.json]
          lifecycle_uninstall_test.go:189: quedan comandos HCD de OpenCode: [/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-analyze.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-approve.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-clarify.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-close.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-define.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-implement.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-slice.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-tasks.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd-verify.md /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstall_SistemaSinRastros1811534899/001/home/.config/opencode/commands/hcd.md]
      FAIL
      FAIL	mem/tests/contract	2.190s
      FAIL
- 2026-12-05 08:09 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 0)
      ok  	mem/tests/contract	1.943s
- 2026-12-05 08:09 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestGlobalGeneratedArtifacts_IncluyeHCD$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.195s
- 2026-12-05 08:09 -05:00 · tarea 3 · verde · vigente · `go build ./... && go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/infrastructure	4.490s
      ok  	mem/tests/contract	107.000s
      ok  	mem/tests/integration	164.809s
      ?   	mem/version	[no test files]
- 2026-12-05 08:12 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 0)
      ok  	mem/tests/contract	(cached)
- 2026-12-05 08:12 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/setup -run '^TestGlobalGeneratedArtifacts_IncluyeHCD$'` (salida 0)
      ok  	mem/adapters/primary/setup	(cached)

## Siguiente
Cerrada con aprobación sobre la revisión 5d45521f3a8b.
