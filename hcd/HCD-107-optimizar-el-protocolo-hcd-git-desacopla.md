# Optimizar el protocolo HCD: git desacoplado, traspaso plan a HCD, tope de splash y menor densidad

ID: HCD-107
Tipo: evolution
Carril: fast
Motivo: Decisiones clave ya fijadas en el plan aprobado; sin decisiones abiertas interdependientes

## Intención
Eliminar el no determinismo y la sobregestion del protocolo HCD en gomemory para agy, Codex, OpenCode y Claude Code: desacoplar git por defecto (hcd_git_flow=off), traspasar planes aprobados con --from-plan sin re-descomponer, limitar splash a una ronda completa mas --recheck acotado y reducir el coste de lectura de normas en skills.


## Alcance
Incluido: P1+P2 ajuste `hcd_git_flow` (`off`|`batch`|`per-unit`, defecto `off`) en `application/ports/settings_repository.go`, `adapters/secondary/persistence/settings.go`, `adapters/primary/cli/cmd_settings.go`, `infrastructure/container.go`, `domain/hcd_branch.go`, `application/usecases/hcd.go`, `adapters/primary/cli/hcd/execute.go` y `adapters/primary/cli/hook_expand.go` (revisando HCD-089/090/091 para alinear con `gitlab-release` §0 y la preferencia 2598); P3 traspaso plan a HCD con parser de árbol atómico en `domain/hcd_doc.go`, `FromPlan` en `application/usecases/hcd.go`, `--from-plan` en `adapters/primary/cli/hcd/execute.go` y plantillas para agy, Codex, OpenCode y Claude Code en `infrastructure/templates/atomic-plan-method.md`, `infrastructure/templates/locales/es/atomic_plan.md.tmpl`, `infrastructure/templates/locales/en/atomic_plan.md.tmpl`, `infrastructure/templates/locales/es/messages.json`, `infrastructure/templates/locales/en/messages.json`, `infrastructure/templates/locales/es/get_context.md.tmpl`, `infrastructure/templates/locales/en/get_context.md.tmpl`, `infrastructure/templates/locales/es/mcp_instructions.md.tmpl`, `infrastructure/templates/locales/en/mcp_instructions.md.tmpl` y `adapters/primary/cli/cmd_hook.go` (revisando HCD-099/100); P4 tope de Splash a 1 ronda completa más `--recheck` acotado en `domain/hcd_definition_review.go`, `domain/hcd_stage.go`, `application/usecases/hcd_definition_review.go`, `adapters/primary/cli/hcd/execute.go` e `infrastructure/templates/hcd/hcd-approve/SKILL.md` (revisando HCD-051/057); P5 reducción de densidad y relecturas de Constitución (`521cfe46f409`) y Playbook (`fd576035ef3f`) en `infrastructure/templates/hcd/` y `infrastructure/templates/hcd/commands/`. Normas aplicadas: Constitución §3, §10, §15, §16, §25.2 y Playbook HCD-AGENT-01, HCD-CLEAN-01..04, HCD-TDD-01.
Excluido: cambios en el repositorio hermano `pi-gomemory` (P6–P7, diferidos a una segunda unidad tras publicar `gomemory`), commits/tags/publicación de release y cambios en `gitlab-release`.

## ¿Qué pasa si no lo hacemos?
Los agentes (agy, Codex, OpenCode y Claude Code) seguirán recibiendo acciones en conflicto (avisos repetidos de rama protegida/`git stash`/`git add -A` frente al flujo en lote de `gitlab-release`), volverán a planificar dos veces tras aprobar un plan, entrarán en rondas ilimitadas de Splash que agrandan el alcance y releerán ~47 KB de Constitución y Playbook hasta 4 veces por unidad.

## Alternativa más barata
Editar solo los archivos `SKILL.md` sin tocar el motor ni los hooks. Insuficiente: el motor seguiría inyectando `warnings` imperativos de git en cada `mem hcd show`, el hook pre-edición seguiría avisando en `main`, `mem hcd start` no podría importar tareas del plan aprobado y `SplashSatisfied` seguiría invalidando revisiones sin soporte de `--recheck`.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Añadir ajuste HCDGitFlow (off|batch|per-unit, defecto off) en SettingsData, persistence.Settings y CLI mem settings --hcd-git-flow → go test ./adapters/secondary/persistence ./adapters/primary/cli -run 'TestHCD107GitFlowSettings'
- [x] 2. Exponer data.git pasivo en HCDView/toResponse, cablear HCDGitFlow en container y retirar avisos repetidos, git stash y git add -A (off por defecto; per-unit opt-in solo en Start/Close) → go test ./domain ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107GitPolicy|TestHCD089|TestHCD090'
- [x] 3. Condicionar el aviso pre-edición HCDProtectedBranchEditWarning en hook_expand.go a hcd_git_flow==per-unit → go test ./adapters/primary/cli -run 'TestHCD107HookExpandBranchPolicy'
- [x] 4. Parsear árbol atómico aprobado en domain/hcd_doc.go y rellenar Intención, Alcance y Checklist en RenderUnitTemplate → go test ./domain -run 'TestHCD107ParseAtomicPlan|TestHCD107RenderUnitFromPlan'
- [x] 5. Añadir FromPlan a usecases.HCD.Start y flag --from-plan <archivo|-> en mem hcd start → go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107StartFromPlan'
- [x] 6. Actualizar plantillas de plan (es/en), agy_plan_approved_gate, protocolo MCP/get_context y memoryProtocolReminder para traspaso plan a HCD en todos los agentes → go test ./adapters/primary/cli -run 'TestHCD107PlanHandoffTemplates|TestHCD099|TestHCD100'
- [x] 7. Imponer tope determinista de 1 ronda completa + modo recheck acotado a hallazgos abiertos en domain/hcd_definition_review.go y domain/hcd_stage.go → go test ./domain -run 'TestHCD107SplashRecheck|TestHCD057Splash'
- [x] 8. Exponer flag --recheck en mem hcd review --kind splash y bloquear segunda ronda completa sin --recheck en RecordDefinitionReview y CLI → go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107SplashRecheck'
- [x] 9. Actualizar las 10 skills HCD y wrappers OpenCode (git delegado a gitlab-release, traspaso sin re-descomponer, lente cerrada de splash, Regla 9 solo al definir o norms_changed, Regla 7 sin conflicto con warnings) → go test ./tests/contract -run 'TestHCD107SkillsProtocol|TestSkillSources|TestHCD'
- [x] 10. Regresión completa de paquetes afectados y compilación (tarea final de regresión, sin rojo previo) → go vet ./... && go test ./domain/... ./application/... ./adapters/primary/cli/... ./adapters/secondary/persistence/... ./tests/contract/... ./tests/integration/...

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-14 19:12 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run 'TestHCD107GitFlowSettings'` (salida 1)
      adapters/secondary/persistence/hcd107_git_flow_settings_test.go:21:76: undefined: domain.HCDGitFlowBatch
      adapters/secondary/persistence/hcd107_git_flow_settings_test.go:21:108: undefined: domain.HCDGitFlowPerUnit
      adapters/secondary/persistence/hcd107_git_flow_settings_test.go:23:5: s.HCDGitFlow undefined (type ports.SettingsData has no field or method HCDGitFlow)
      adapters/secondary/persistence/hcd107_git_flow_settings_test.go:28:12: after.HCDGitFlow undefined (type ports.SettingsData has no field or method HCDGitFlow)
      adapters/secondary/persistence/hcd107_git_flow_settings_test.go:28:12: too many errors
      FAIL	mem/adapters/secondary/persistence [build failed]
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd107_git_flow_settings_test.go:13:12: undefined: formatHCDGitFlow
      adapters/primary/cli/hcd107_git_flow_settings_test.go:13:31: s.HCDGitFlow undefined (type ports.SettingsData has no field or method HCDGitFlow)
      adapters/primary/cli/hcd107_git_flow_settings_test.go:18:13: undefined: applyHCDGitFlow
      adapters/primary/cli/hcd107_git_flow_settings_test.go:22:7: s.HCDGitFlow undefined (type ports.SettingsData has no field or method HCDGitFlow)
      adapters/primary/cli/hcd107_git_flow_settings_test.go:22:35: undefined: domain.HCDGitFlowPerUnit
      adapters/primary/cli/hcd107_git_flow_settings_test.go:23:33: s.HCDGitFlow undefined (type ports.SettingsData has no field or method HCDGitFlow)
      adapters/primary/cli/hcd107_git_flow_settings_test.go:23:52: undefined: domain.HCDGitFlowPerUnit
      adapters/primary/cli/hcd107_git_flow_settings_test.go:25:12: undefined: formatHCDGitFlow
      adapters/primary/cli/hcd107_git_flow_settings_test.go:25:31: s.HCDGitFlow undefined (type ports.SettingsData has no field or method HCDGitFlow)
      adapters/primary/cli/hcd107_git_flow_settings_test.go:29:12: undefined: applyHCDGitFlow
      adapters/primary/cli/hcd107_git_flow_settings_test.go:29:12: too many errors
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-14 19:13 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run 'TestHCD107GitFlowSettings'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.927s
      ok  	mem/adapters/primary/cli	0.391s
- 2026-12-14 19:14 -05:00 · tarea 2 · rojo observado · caducada · `go test ./domain ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107GitPolicy|TestHCD089|TestHCD090'` (salida 1)
      # mem/domain [mem/domain.test]
      domain/hcd107_git_policy_test.go:21:22: undefined: HCDNoGitInfo
      domain/hcd107_git_policy_test.go:22:79: undefined: HCDNoGitInfo
      FAIL	mem/domain [build failed]
      # mem/adapters/primary/cli/hcd [mem/adapters/primary/cli/hcd.test]
      adapters/primary/cli/hcd/hcd107_git_data_test.go:13:3: unknown field Git in struct literal of type usecases.HCDView
      adapters/primary/cli/hcd/hcd107_git_data_test.go:13:18: undefined: usecases.HCDGitInfo
      adapters/primary/cli/hcd/hcd107_git_data_test.go:26:29: undefined: usecases.HCDGitInfo
      # mem/application/usecases_test [mem/application/usecases.test]
      application/usecases/hcd107_git_policy_test.go:24:10: view.Git undefined (type usecases.HCDView has no field or method Git)
      application/usecases/hcd107_git_policy_test.go:25:77: view.Git undefined (type usecases.HCDView has no field or method Git)
      application/usecases/hcd107_git_policy_test.go:40:10: view.Git undefined (type usecases.HCDView has no field or method Git)
      application/usecases/hcd107_git_policy_test.go:41:61: view.Git undefined (type usecases.HCDView has no field or method Git)
      application/usecases/hcd107_git_policy_test.go:55:9: env.uc.ConfigureGitFlow undefined (type *usecases.HCD has no field or method ConfigureGitFlow)
      application/usecases/hcd107_git_policy_test.go:84:9: env.uc.ConfigureGitFlow undefined (type *usecases.HCD has no field or method ConfigureGitFlow)
      FAIL	mem/application/usecases [build failed]
      FAIL	mem/adapters/primary/cli/hcd [build failed]
      FAIL
- 2026-12-14 19:16 -05:00 · tarea 2 · verde · caducada · `go test ./domain ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107GitPolicy|TestHCD089|TestHCD090'` (salida 0)
      ok  	mem/domain	0.322s
      ok  	mem/application/usecases	5.792s
      ok  	mem/adapters/primary/cli/hcd	0.264s
- 2026-12-14 19:17 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD107HookExpandBranchPolicy'` (salida 1)
      --- FAIL: TestHCD107HookExpandBranchPolicy (0.00s)
          hcd107_hook_expand_branch_test.go:22: flow="" must not warn about protected branch on edit: {"hookSpecificOutput":{"additionalContext":"[gomemory expand] gomemory HCD · vas a editar código de la unidad HCD activa en la rama protegida «main». Propón a la persona crear antes la rama de la unidad (`mem hcd show` da el comando `git switch -c …`). Este aviso no bloquea y no se repite en la sesión.","hookEventName":"PreToolUse"}}
      FAIL
      FAIL	mem/adapters/primary/cli	0.394s
      FAIL
- 2026-12-14 19:17 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD107HookExpandBranchPolicy'` (salida 0)
      ok  	mem/adapters/primary/cli	0.387s
- 2026-12-14 19:18 -05:00 · tarea 4 · rojo observado · caducada · `go test ./domain -run 'TestHCD107ParseAtomicPlan|TestHCD107RenderUnitFromPlan'` (salida 1)
      # mem/domain [mem/domain.test]
      domain/hcd107_plan_handoff_test.go:22:15: undefined: ParseAtomicPlan
      domain/hcd107_plan_handoff_test.go:52:15: undefined: ParseAtomicPlan
      domain/hcd107_plan_handoff_test.go:59:15: undefined: ParseAtomicPlan
      domain/hcd107_plan_handoff_test.go:69:10: undefined: AtomicPlan
      domain/hcd107_plan_handoff_test.go:73:12: undefined: AtomicPlanTask
      domain/hcd107_plan_handoff_test.go:79:14: undefined: RenderUnitFromPlan
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-14 19:19 -05:00 · tarea 4 · verde · caducada · `go test ./domain -run 'TestHCD107ParseAtomicPlan|TestHCD107RenderUnitFromPlan'` (salida 0)
      ok  	mem/domain	0.281s
- 2026-12-14 19:20 -05:00 · tarea 5 · rojo observado · caducada · `go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107StartFromPlan'` (salida 1)
      # mem/application/usecases_test [mem/application/usecases.test]
      application/usecases/hcd107_start_from_plan_test.go:24:3: unknown field PlanRaw in struct literal of type usecases.HCDStartInput
      application/usecases/hcd107_start_from_plan_test.go:48:3: unknown field PlanRaw in struct literal of type usecases.HCDStartInput
      FAIL	mem/application/usecases [build failed]
      --- FAIL: TestHCD107StartFromPlan_CLIFromStdinAndFile (0.16s)
          hcd107_start_from_plan_test.go:23: exit=2 stderr= stdout={"protocol_version":2,"ok":false,"unit_id":"","kind":"","lane":"","state":"","stage":"","doc_path":"","definition_revision":"","work_revision":"","approved":false,"constitution_revision":"","playbook_revision":"","norms_changed":false,"fingerprint":"","tasks":[],"pending_checks":[],"red_missing":[],"findings":[],"next_action":{"skill":"","command":"","why":""},"warnings":[],"error":{"code":"usage","message":"flag no admitido en start: --from-plan"},"data":{}}
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	0.450s
      FAIL
- 2026-12-14 19:20 -05:00 · tarea 5 · verde · caducada · `go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107StartFromPlan'` (salida 0)
      ok  	mem/application/usecases	0.700s
      ok  	mem/adapters/primary/cli/hcd	0.866s
- 2026-12-14 19:21 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD107PlanHandoffTemplates|TestHCD099|TestHCD100'` (salida 1)
      --- FAIL: TestHCD107PlanHandoffTemplates (0.00s)
          hcd107_plan_handoff_templates_test.go:16: atomic-plan-method.md: falta traspaso con --from-plan
          hcd107_plan_handoff_templates_test.go:16: locales/es/atomic_plan.md.tmpl: falta traspaso con --from-plan
          hcd107_plan_handoff_templates_test.go:16: locales/en/atomic_plan.md.tmpl: falta traspaso con --from-plan
          hcd107_plan_handoff_templates_test.go:23: agy_plan_approved_gate (es) no indica --from-plan: COMPUERTA HCD — la persona aprobó el artefacto del plan. Antes de modificar archivos, ejecuta `mem hcd show --json --client agy`. Si no hay unidad activa, propón a la persona tipo (fix|feature|evolution|technical), carril (fast|full) y título siguiendo la skill hcd, y espera su confirmación antes de implementar; si la descarta, implementa sin unidad. Si hay unidad activa, sigue su next_action. Guarda con save_memory las decisiones del plan aprobado.
          hcd107_plan_handoff_templates_test.go:27: get_context.md.tmpl (es) no indica --from-plan
          hcd107_plan_handoff_templates_test.go:31: mcp_instructions.md.tmpl (es) no indica --from-plan
          hcd107_plan_handoff_templates_test.go:23: agy_plan_approved_gate (en) no indica --from-plan: HCD GATE — the person approved the plan artifact. Before modifying files, run `mem hcd show --json --client agy`. If there is no active unit, propose a kind (fix|feature|evolution|technical), lane (fast|full) and title to the person following the hcd skill, and wait for confirmation before implementing; if they decline, implement without a unit. If a unit is active, follow its next_action. Save the decisions of the approved plan with save_memory.
          hcd107_plan_handoff_templates_test.go:27: get_context.md.tmpl (en) no indica --from-plan
          hcd107_plan_handoff_templates_test.go:31: mcp_instructions.md.tmpl (en) no indica --from-plan
          hcd107_plan_handoff_templates_test.go:36: memoryProtocolReminder no indica --from-plan
      FAIL
      FAIL	mem/adapters/primary/cli	0.423s
      FAIL
- 2026-12-14 19:22 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD107PlanHandoffTemplates|TestHCD099|TestHCD100'` (salida 0)
      ok  	mem/adapters/primary/cli	0.765s
- 2026-12-14 19:23 -05:00 · tarea 7 · rojo observado · caducada · `go test ./domain -run 'TestHCD107SplashRecheck|TestHCD057Splash'` (salida 1)
      # mem/domain_test [mem/domain.test]
      domain/hcd107_splash_recheck_test.go:33:66: unknown field Recheck in struct literal of type domain.HCDDefinitionReviewPayload
      domain/hcd107_splash_recheck_test.go:48:66: unknown field Recheck in struct literal of type domain.HCDDefinitionReviewPayload
      domain/hcd107_splash_recheck_test.go:57:66: unknown field Recheck in struct literal of type domain.HCDDefinitionReviewPayload
      domain/hcd107_splash_recheck_test.go:70:4: unknown field Recheck in struct literal of type domain.HCDDefinitionReviewPayload
      domain/hcd107_splash_recheck_test.go:84:4: unknown field Recheck in struct literal of type domain.HCDDefinitionReviewPayload
      domain/hcd107_splash_recheck_test.go:97:4: unknown field Recheck in struct literal of type domain.HCDDefinitionReviewPayload
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-14 19:23 -05:00 · tarea 7 · verde · caducada · `go test ./domain -run 'TestHCD107SplashRecheck|TestHCD057Splash'` (salida 0)
      ok  	mem/domain	0.299s
- 2026-12-14 19:24 -05:00 · tarea 8 · rojo observado · caducada · `go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107SplashRecheck'` (salida 1)
      ok  	mem/application/usecases	2.929s
      --- FAIL: TestHCD107SplashRecheck_CLIFlag (1.86s)
          hcd107_splash_recheck_test.go:80: st-2 --recheck failed: {ProtocolVersion:2 OK:false UnitID: Kind: Lane: State: Stage: DocPath: DefinitionRev: WorkRev: Approved:false ConstitutionRev: PlaybookRev: NormsChanged:false Fingerprint: Tasks:[] PendingChecks:[] RedMissing:[] Findings:[] NextAction:{Skill: Command: Why:} Warnings:[] Error:0x64d4fc8d6c60 Data:map[]}
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	2.200s
      FAIL
- 2026-12-14 19:25 -05:00 · tarea 8 · verde · caducada · `go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107SplashRecheck'` (salida 0)
      ok  	mem/application/usecases	(cached)
      ok  	mem/adapters/primary/cli/hcd	2.632s
- 2026-12-14 19:26 -05:00 · tarea 9 · rojo observado · caducada · `go test ./tests/contract -run 'TestHCD107SkillsProtocol|TestSkillSources|TestHCD'` (salida 1)
          hcd107_skills_protocol_test.go:27: hcd-verify: todavía obliga a releer Constitución y Playbook en 4 pasos
          hcd107_skills_protocol_test.go:30: hcd-verify: Regla 9 debe indicar lectura al definir/norms_changed y cita por huella
          hcd107_skills_protocol_test.go:35: hcd-verify: Regla 7 debe aclarar que los warnings son informativos frente a next_action
          hcd107_skills_protocol_test.go:27: hcd-analyze: todavía obliga a releer Constitución y Playbook en 4 pasos
          hcd107_skills_protocol_test.go:30: hcd-analyze: Regla 9 debe indicar lectura al definir/norms_changed y cita por huella
          hcd107_skills_protocol_test.go:35: hcd-analyze: Regla 7 debe aclarar que los warnings son informativos frente a next_action
          hcd107_skills_protocol_test.go:27: hcd-close: todavía obliga a releer Constitución y Playbook en 4 pasos
          hcd107_skills_protocol_test.go:30: hcd-close: Regla 9 debe indicar lectura al definir/norms_changed y cita por huella
          hcd107_skills_protocol_test.go:35: hcd-close: Regla 7 debe aclarar que los warnings son informativos frente a next_action
          hcd107_skills_protocol_test.go:56: hcd: debe delegar ramas/lotes/PR a gitlab-release
          hcd107_skills_protocol_test.go:56: hcd-implement: debe delegar ramas/lotes/PR a gitlab-release
          hcd107_skills_protocol_test.go:53: hcd-close: no debe mencionar git add -A ni git stash
          hcd107_skills_protocol_test.go:65: hcd: debe documentar el traspaso del plan aprobado sin re-descomponer
          hcd107_skills_protocol_test.go:65: hcd-define: debe documentar el traspaso del plan aprobado sin re-descomponer
          hcd107_skills_protocol_test.go:65: hcd-tasks: debe documentar el traspaso del plan aprobado sin re-descomponer
          hcd107_skills_protocol_test.go:73: hcd-approve: falta flujo --recheck para segundas rondas
          hcd107_skills_protocol_test.go:76: hcd-approve: la lente de splash no debe incluir 'supuestos sin evidencia' abierto
      FAIL
      FAIL	mem/tests/contract	6.478s
      FAIL
- 2026-12-14 19:27 -05:00 · tarea 9 · falló · caducada · `go test ./tests/contract -run 'TestHCD107SkillsProtocol|TestSkillSources|TestHCD'` (salida 1)
      --- FAIL: TestHCD107SkillsProtocol (0.00s)
          hcd107_skills_protocol_test.go:53: hcd-implement: no debe mencionar git add -A ni git stash
      FAIL
      FAIL	mem/tests/contract	6.412s
      FAIL
- 2026-12-14 19:28 -05:00 · tarea 9 · verde · caducada · `go test ./tests/contract -run 'TestHCD107SkillsProtocol|TestSkillSources|TestHCD'` (salida 0)
      ok  	mem/tests/contract	6.432s
- 2026-12-14 19:28 -05:00 · tarea 10 · falló · caducada · `go vet ./... && go test ./domain/... ./application/... ./adapters/primary/cli/... ./adapters/secondary/persistence/... ./tests/contract/... ./tests/integration/...` (salida 1)
        ○ .claude/settings.json: no encontrado
        ○ .claude/settings.json: sin permisos de gomemory
        ○ opencode.json: sin permisos de gomemory
        ○ /Users/josegomezj/.config/opencode/plugins/gomemory.ts no se elimina — es de ámbito de usuario y lo comparten todos tus proyectos; bórralo a mano si ya no usas gomemory en ninguno.
        ○ envoltorios nativos: no encontrados
        ⚠ .claude/plugins/gomemory: /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestRemoveClaudePlugin_EnlaceNoSeSigue1651405724/002/.claude/plugins es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
        ✓ .claude/settings.json: hooks de gomemory removidos
        ⚠ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestRemoveNativeWrappers_EnlaceNoSeSigue1782082291/001/.claude es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
        ⚠ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestRemoveNativeWrappers_EnlaceNoSeSigue1782082291/001/.claude es un enlace simbólico: gomemory no escribe a través de él porque modificaría un archivo fuera del proyecto
        ○ envoltorios nativos: no encontrados
      FAIL
      FAIL	mem/adapters/primary/cli	43.764s
      ok  	mem/adapters/primary/cli/clikit	0.203s
      ok  	mem/adapters/primary/cli/hcd	31.210s
      ok  	mem/adapters/primary/cli/review	5.275s
      ok  	mem/adapters/primary/cli/socratica	3.236s
      ok  	mem/adapters/secondary/persistence	39.438s
      ok  	mem/tests/contract	153.847s
      ok  	mem/tests/integration	91.117s
      FAIL
- 2026-12-14 19:32 -05:00 · tarea 10 · falló · caducada · `go vet ./... && go test ./domain/... ./application/... ./adapters/primary/cli/... ./adapters/secondary/persistence/... ./tests/contract/... ./tests/integration/...` (salida 1)
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ?   	mem/application/ports	[no test files]
      --- FAIL: TestHCD057SplashResult (2.25s)
          hcd_splash_result_test.go:176: start att-3 failed: validation error: definition review transition: full splash round already completed for this unit; use --recheck to re-verify only open findings
      FAIL
      FAIL	mem/application/usecases	90.601s
      ok  	mem/adapters/primary/cli	32.920s
      ok  	mem/adapters/primary/cli/clikit	(cached)
      ok  	mem/adapters/primary/cli/hcd	(cached)
      ok  	mem/adapters/primary/cli/review	(cached)
      ok  	mem/adapters/primary/cli/socratica	(cached)
      ok  	mem/adapters/secondary/persistence	(cached)
      ok  	mem/tests/contract	139.826s
      ok  	mem/tests/integration	(cached)
      FAIL
- 2026-12-14 19:35 -05:00 · tarea 10 · verde · vigente · `go vet ./... && go test ./domain/... ./application/... ./adapters/primary/cli/... ./adapters/secondary/persistence/... ./tests/contract/... ./tests/integration/...` (salida 0)
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	88.224s
      ok  	mem/adapters/primary/cli	32.922s
      ok  	mem/adapters/primary/cli/clikit	(cached)
      ok  	mem/adapters/primary/cli/hcd	(cached)
      ok  	mem/adapters/primary/cli/review	(cached)
      ok  	mem/adapters/primary/cli/socratica	(cached)
      ok  	mem/adapters/secondary/persistence	(cached)
      ok  	mem/tests/contract	139.031s
      ok  	mem/tests/integration	(cached)
- 2026-12-14 19:38 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/persistence ./adapters/primary/cli -run 'TestHCD107GitFlowSettings'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.261s
      ok  	mem/adapters/primary/cli	0.382s
- 2026-12-14 19:38 -05:00 · tarea 2 · verde · vigente · `go test ./domain ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107GitPolicy|TestHCD089|TestHCD090'` (salida 0)
      ok  	mem/domain	0.172s
      ok  	mem/application/usecases	5.700s
      ok  	mem/adapters/primary/cli/hcd	0.255s
- 2026-12-14 19:38 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD107HookExpandBranchPolicy'` (salida 0)
      ok  	mem/adapters/primary/cli	0.353s
- 2026-12-14 19:38 -05:00 · tarea 4 · verde · vigente · `go test ./domain -run 'TestHCD107ParseAtomicPlan|TestHCD107RenderUnitFromPlan'` (salida 0)
      ok  	mem/domain	0.148s
- 2026-12-14 19:38 -05:00 · tarea 5 · verde · vigente · `go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107StartFromPlan'` (salida 0)
      ok  	mem/application/usecases	0.627s
      ok  	mem/adapters/primary/cli/hcd	0.787s
- 2026-12-14 19:38 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD107PlanHandoffTemplates|TestHCD099|TestHCD100'` (salida 0)
      ok  	mem/adapters/primary/cli	0.376s
- 2026-12-14 19:38 -05:00 · tarea 7 · verde · vigente · `go test ./domain -run 'TestHCD107SplashRecheck|TestHCD057Splash'` (salida 0)
      ok  	mem/domain	(cached)
- 2026-12-14 19:38 -05:00 · tarea 8 · verde · vigente · `go test ./application/usecases ./adapters/primary/cli/hcd -run 'TestHCD107SplashRecheck'` (salida 0)
      ok  	mem/application/usecases	2.627s
      ok  	mem/adapters/primary/cli/hcd	2.339s
- 2026-12-14 19:38 -05:00 · tarea 9 · verde · vigente · `go test ./tests/contract -run 'TestHCD107SkillsProtocol|TestSkillSources|TestHCD'` (salida 0)
      ok  	mem/tests/contract	5.717s

## Siguiente
Cerrada con aprobación sobre la revisión 024f9b48cc52.
