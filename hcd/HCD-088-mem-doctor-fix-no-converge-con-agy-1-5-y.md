# mem doctor --fix no converge con agy 1.5 y el contrato de hooks no está comprobado en esa versión

ID: HCD-088
Tipo: fix
Carril: fast
Motivo: Fix con reproducción clara; una decisión sobre qué versiones de agy aceptar que se aclara antes de implementar

## Intención
Que `mem doctor` diga la verdad sobre agy 1.5.25. Primero hay que comprobar con una sesión real si el contrato de hooks sigue igual; según lo que se observe, se acepta la versión o el doctor explica qué cambió. Además, `mem doctor --fix` no debe proponer una acción que no puede resolver un aviso de versión.

Antecedentes: HCD-015 observó el contrato en agy 1.4.12 (`docs/evidence/hcd015/agy-native.md`, memoria 1554). HCD-019 flexibilizó la comprobación para aceptar los parches de la serie 1.4.x (`isAgyVersionCompatible`, `adapters/primary/setup/agy_setup.go:191`). Ninguna unidad decidió cómo tratar una serie nueva.

## Reproducción
Con agy 1.5.25 instalado y los hooks de gomemory en `~/.gemini/config/hooks.json` (grupo `gomemory-lifecycle` con `hook agy PreInvocation`), `mem doctor --json` marca `agy · user · plan_entry` como `outdated` con el detalle `agy "1.5.25" sin comprobar; contrato observado en 1.4.12`, y cuenta un problema. `mem doctor --fix --yes` propone y ejecuta `mem setup-mcp --scope global --agents agy`, que termina bien, pero el informe dice «problemas 1 → 1 · acciones pendientes: 1»: reinstalar la configuración no cambia la versión de agy, así que el plan nunca converge. Observado el 2026-12-07 con mem 2.66.4.

## Alcance
Incluido: (1) sonda real de agy 1.5.25 con el método de HCD-015: proyecto y `GOMEMORY_DATA_HOME` temporales, un hook en `.agents/hooks.json` que registra stdin y responde datos sintéticos, `agy -p` con un comando de terminal, sin credenciales ni historial; registrar en `docs/evidence/hcd088/agy-1.5.25.md` los eventos `SessionStart`, `PreInvocation`, `PreToolUse`, `PostToolUse` y `Stop` con los campos que usa `planAgyHookFor` (`conversationId`, `workspacePaths`, `invocationNum`, `lastUserInput`, `toolCall.name`, `toolCall.args.CommandLine`, `toolCall.args.Path`, `fullyIdle`, `transcriptPath`) y si `injectSteps`/`ephemeralMessage` siguen llegando al transcript; (2) qué versiones acepta el doctor (Q1): una lista explícita de series comprobadas en `agy_setup.go`, cada una con la ruta de su evidencia; si el contrato no cambió se añade la serie 1.5 junto a la 1.4, y una serie nueva (1.6, 2.0) sigue saliendo como sin comprobar con un detalle que nombra las series comprobadas; si el contrato cambió, el canal sigue `outdated` con un detalle que dice qué campo o salida cambió, y se abre otra unidad para adaptar el hook; (3) un canal `outdated` solo por versión sin comprobar no recibe acción en `mem doctor --fix` ni remedio `mem setup-mcp` en el informe, y muestra qué falta (comprobar la versión), para que el plan converja; los demás casos de agy, como un grupo manual, conservan su remedio; (4) pruebas del inspector, del plan de `--fix` y de los remedios; (5) CHANGELOG y documentación de agy.

Excluido: (1) adaptar el hook a un contrato distinto, si la sonda lo encuentra (otra unidad); (2) observar la sesión interactiva, los subagentes o `/compact`, que HCD-015 tampoco cubrió; (3) otros agentes; (4) commit y release.

Normas: Constitución §10 y §18 (evidencia reproducible, documentación); Playbook HCD-DEF-01, HCD-FLOW-02, HCD-EVIDENCE-01, HCD-TASK-01 y HCD-TDD-01. Privacidad: la evidencia no guarda prompts reales, credenciales ni rutas personales; se redacta con datos sintéticos.

## ¿Qué pasa si no lo hacemos?
`mem doctor --strict` falla en esta máquina por un aviso que nadie puede resolver, y `--fix` repite una acción inútil en cada ejecución. Si el contrato de agy 1.5 cambió, nadie lo sabe: los hooks se ejecutan (hay 5 eventos `budget_trimmed` de agy en 7 días), pero un campo renombrado dejaría sin efecto el bootstrap, las reglas o la observación de comandos sin aviso.

## Alternativa más barata
Subir la constante a la serie 1.5.x sin observar nada. Resuelve el aviso, pero afirma una compatibilidad que nadie comprobó, que es justo lo que el aviso pretende evitar. Y no arregla que `--fix` proponga acciones que no convergen.


## Aclaraciones
- [x] Q1. Si la sonda muestra que el contrato de hooks de agy 1.5.25 no cambió, ¿cómo amplía el doctor la compatibilidad? 1) Lista explícita de series comprobadas (1.4.x y 1.5.x), cada una con su evidencia; una serie nueva vuelve a salir como sin comprobar (recomendada: mantiene la garantía de HCD-019 y deja claro qué se observó). 2) Aceptar cualquier versión igual o mayor que 1.4.12, sin avisar de series nuevas. 3) Aceptar cualquier versión, pero mostrar las series no comprobadas como aviso informativo que no cuenta como problema. → 1 — Lista explícita de series comprobadas (1.4.x y 1.5.x), cada una con su evidencia; una serie nueva vuelve a salir como sin comprobar

## Checklist
- [x] 1. La reproducción ya no falla: `mem doctor --fix` no propone `setup-mcp` para un agy con versión sin comprobar y su plan converge → `go test ./adapters/primary/cli -run '^TestBuildFixPlan_AgyVersionSinComprobarNoPropone$' -count=1`
- [x] 2. Sustituir la comprobación de versión de agy por una lista explícita de series comprobadas con su evidencia, y marcar sin corrección automática el canal desactualizado solo por versión → `go test ./adapters/primary/setup -run '^TestInspectAgyEntry_SeriesComprobadas$' -count=1`
- [x] 3. Quitar el remedio `setup-mcp` del informe y de `--json` para un canal sin corrección automática, y mostrar qué falta → `go test ./adapters/primary/cli -run '^TestDoctorRemedies_AgyVersionSinComprobar$' -count=1`
- [x] 4. Registrar la evidencia parcial de la sonda de agy 1.5.25 y su bloqueo → `grep -q 'PERMISSION_DENIED' docs/evidence/hcd088/agy-1.5.25.md && grep -q 'rootConversationId' docs/evidence/hcd088/agy-1.5.25.md`
- [x] 5. Documentar el cambio en CHANGELOG y en la documentación de agy → `grep -q 'HCD-088' CHANGELOG.md && grep -rq 'HCD-088' docs/MANUAL.md docs/AGENT-INTEGRATION.md`
- [x] 6. Pasar la regresión completa → `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/primary/cli ./adapters/primary/setup -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 10:49 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestBuildFixPlan_AgyVersionSinComprobarNoPropone$' -count=1` (salida 1)
      --- FAIL: TestBuildFixPlan_AgyVersionSinComprobarNoPropone (0.00s)
          hcd088_agy_version_test.go:36: una versión sin comprobar no se repara con un comando: plan [mem setup-mcp --scope global --agents agy]
      FAIL
      FAIL	mem/adapters/primary/cli	0.404s
      FAIL
- 2026-12-07 10:49 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestDoctorRemedies_AgyVersionSinComprobar$' -count=1` (salida 1)
          hcd088_agy_version_test.go:60: el informe no debe proponer un comando que no lo resuelve:
              Qué hacer:
                Afecta a 1 canal(es): agy · user · plan_entry
                  • al entrar en modo plan, el agente no recibe el método de descomposición ni el historial del proyecto, y planifica sin ese contexto
                  ⚠ afecta a todos los proyectos de esta máquina, no solo a este
                  → mem setup-mcp --scope global --agents agy
          hcd088_agy_version_test.go:63: el informe debe decir qué falta:
              Qué hacer:
                Afecta a 1 canal(es): agy · user · plan_entry
                  • al entrar en modo plan, el agente no recibe el método de descomposición ni el historial del proyecto, y planifica sin ese contexto
                  ⚠ afecta a todos los proyectos de esta máquina, no solo a este
                  → mem setup-mcp --scope global --agents agy
          hcd088_agy_version_test.go:82: --json no debe dar remedio a una versión sin comprobar: [{Agent:agy State:outdated Remedio:mem setup-mcp --scope global --agents agy}]
      FAIL
      FAIL	mem/adapters/primary/cli	0.235s
      FAIL
- 2026-12-07 10:49 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestInspectAgyEntry_SeriesComprobadas$' -count=1` (salida 1)
      # mem/adapters/primary/setup [mem/adapters/primary/setup.test]
      adapters/primary/setup/hcd015_agy_setup_test.go:244:71: ch.NoRemedy undefined (type domain.ActivationChannel has no field or method NoRemedy)
      adapters/primary/setup/hcd015_agy_setup_test.go:250:46: ch.NoRemedy undefined (type domain.ActivationChannel has no field or method NoRemedy)
      adapters/primary/setup/hcd015_agy_setup_test.go:260:85: ch.NoRemedy undefined (type domain.ActivationChannel has no field or method NoRemedy)
      FAIL	mem/adapters/primary/setup [build failed]
      FAIL
- 2026-12-07 10:49 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run '^TestInspectAgyEntry_SeriesComprobadas$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.217s
- 2026-12-07 10:50 -05:00 · tarea 3 · falló · caducada · `go test ./adapters/primary/cli -run '^TestDoctorRemedies_AgyVersionSinComprobar$' -count=1` (salida 1)
      --- FAIL: TestDoctorRemedies_AgyVersionSinComprobar (0.00s)
          hcd088_agy_version_test.go:63: el informe debe decir qué falta:
              Sin corrección automática:
                agy · user · plan_entry: agy "1.5.25" sin comprobar; contrato de hooks comprobado en 1.4.x (docs/evidence/hcd015/agy-native.md). Hace falta observar esta serie en una sesión real
      FAIL
      FAIL	mem/adapters/primary/cli	0.299s
      FAIL
- 2026-12-07 10:50 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run '^TestBuildFixPlan_AgyVersionSinComprobarNoPropone$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.292s
- 2026-12-07 10:50 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run '^TestDoctorRemedies_AgyVersionSinComprobar$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.274s
- 2026-12-07 10:50 -05:00 · tarea 4 · verde · caducada · `grep -q 'PERMISSION_DENIED' docs/evidence/hcd088/agy-1.5.25.md && grep -q 'rootConversationId' docs/evidence/hcd088/agy-1.5.25.md` (salida 0)
- 2026-12-07 10:50 -05:00 · tarea 4 · rojo NO observado (el comando pasó) · caducada · `grep -q 'PERMISSION_DENIED' docs/evidence/hcd088/agy-1.5.25.md && grep -q 'rootConversationId' docs/evidence/hcd088/agy-1.5.25.md` (salida 0)
- 2026-12-07 10:50 -05:00 · tarea 5 · rojo observado · caducada · `grep -q 'HCD-088' CHANGELOG.md && grep -rq 'HCD-088' docs/MANUAL.md docs/AGENT-INTEGRATION.md` (salida 1)
- 2026-12-07 10:51 -05:00 · tarea 5 · verde · vigente · `grep -q 'HCD-088' CHANGELOG.md && grep -rq 'HCD-088' docs/MANUAL.md docs/AGENT-INTEGRATION.md` (salida 0)
- 2026-12-07 10:51 -05:00 · tarea 6 · verde · vigente · `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/primary/cli ./adapters/primary/setup -count=1` (salida 0)
      ok  	mem/adapters/secondary/i18n	0.132s
      ok  	mem/adapters/secondary/launcher	0.533s
      ok  	mem/adapters/secondary/persistence	29.480s
      ok  	mem/adapters/secondary/release	0.576s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.184s
      ok  	mem/adapters/secondary/speckit	0.147s
      ok  	mem/adapters/secondary/tokens	0.130s
      ok  	mem/adapters/secondary/usage	0.126s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	36.699s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.285s
      ok  	mem/domain/i18n	0.119s
      ok  	mem/infrastructure	1.613s
      ok  	mem/tests/contract	85.405s
      ok  	mem/tests/integration	44.570s
      ?   	mem/version	[no test files]
      ok  	mem/adapters/primary/cli	66.124s
      ok  	mem/adapters/primary/setup	3.950s
- 2026-12-07 10:54 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run '^TestBuildFixPlan_AgyVersionSinComprobarNoPropone$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.246s
- 2026-12-07 10:54 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/setup -run '^TestInspectAgyEntry_SeriesComprobadas$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.141s
- 2026-12-07 10:54 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run '^TestDoctorRemedies_AgyVersionSinComprobar$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.255s
- 2026-12-07 10:54 -05:00 · tarea 4 · verde · vigente · `grep -q 'PERMISSION_DENIED' docs/evidence/hcd088/agy-1.5.25.md && grep -q 'rootConversationId' docs/evidence/hcd088/agy-1.5.25.md` (salida 0)
- 2026-12-07 10:54 -05:00 · tarea 4 · rojo observado · caducada · `grep -q 'PERMISSION_DENIED' docs/evidence/hcd088/agy-1.5.25.md && grep -q 'rootConversationId' docs/evidence/hcd088/agy-1.5.25.md` (salida 2)
      grep: docs/evidence/hcd088/agy-1.5.25.md: No such file or directory
- 2026-12-07 10:54 -05:00 · tarea 4 · verde · vigente · `grep -q 'PERMISSION_DENIED' docs/evidence/hcd088/agy-1.5.25.md && grep -q 'rootConversationId' docs/evidence/hcd088/agy-1.5.25.md` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión e51e3862a81f.
