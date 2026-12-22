# Puerta y paso de hcd-fusion en el motor HCD

ID: HCD-131
Tipo: evolution
Carril: full
Motivo: Decisiones interdependientes sobre el contrato del motor HCD (Stage, NextAction, Analyze/Close, fast vs full y compatibilidad v2)

## Intención
Hacer que el motor mem hcd invoque y exija /hcd-fusion antes del cierre cuando corresponda, en lugar de depender solo del texto de las skills.


## Alcance
Incluido: detección y validación del estado de fusión en el motor HCD (`domain/hcd_stage.go` y `domain/hcd_doc.go`), manteniendo los 9 `Stage` de `ProtocolVersion 2`: lectura de la sección `## Fusión` del documento (`work_revision` vigente + `Resultado:` no vacío, sin comando nuevo ni tabla SQLite); emisión de `next_action.skill = "hcd-fusion"` cuando todas las tareas ya tienen verde y falta fusión vigente (antes de `--stale` y antes de `hcd-close`); puerta `CRITICAL` (`FUSION-MISSING` / `FUSION-INVALID`) en `Analyze()` y `Close()` para ambos carriles (`full` exige revisión y rechaza `omitida:`; `fast` acepta revisión u `omitida: <motivo>` con motivo no vacío); sincronización de las skills afectadas (`hcd`, `hcd-verify`, `hcd-fusion`, `hcd-close`) y pruebas unitarias y de contrato.
Hogar canónico: `domain/hcd_stage.go` (derivación de estado, `FusionSatisfied`, `Stage`, `NextAction`, `Analyze`) y `domain/hcd_doc.go` (lectura pura de `## Fusión` sin alterar `definitionSections` ni `workSections`); reutilizar `lineValue`, `isPending` y `WorkRevision` existentes, sin lógica duplicada en adaptadores CLI.
Excluido: cambios en `mem hcd impact` o cálculo automático de líneas/ciclos dentro del motor; cambios en `pi-gomemory`; migraciones destructivas sobre unidades ya cerradas (`StageClosed`); commits, PR o publicación (`gitlab-release`).

## Antecedentes e impacto
- `HCD-120` (v2.75.0) introdujo §16.1, `HCD-QUALITY-01..07` y la skill `/hcd-fusion`, pero excluyó explícitamente la puerta en el motor (`FusionSatisfied` en `domain/hcd_stage.go` y cambios de `Stage()`) a la espera de un piloto de 3 unidades.
- Desde `HCD-120` se cerraron 7 unidades (`HCD-121` a `HCD-127`), todas en carril `fast`: en todas se escribió `## Fusión` por disciplina de la skill, pero el motor nunca emitió `next_action: hcd-fusion` ni impidió cerrar sin ella.
- Impacto: `domain/hcd_stage.go` (`Stage`, `NextAction`, `Analyze`), `domain/hcd_doc.go` (`ParseUnitDoc` / lectura de `## Fusión`), `application/usecases/hcd_lifecycle.go` (`Close`), `application/usecases/hcd_verify.go` (`verifiable` si cambia `Stage`), y plantillas en `infrastructure/templates/hcd/`. Sin dependencias externas nuevas (`HCD-DEPS-01` no aplica). Normas aplicables: §16.1 de la Constitución (`c6817f49005c`) y `HCD-QUALITY-01..07`, `HCD-EVIDENCE-01`, `HCD-TASK-01` del Playbook (`7b71397043de`).

## ¿Qué pasa si no lo hacemos?
`/hcd-fusion` sigue dependiendo al 100 % de que cada agente recuerde y obedezca el texto de `hcd-verify` y `hcd-close`. Como la regla central de HCD es seguir `next_action` del motor, `mem hcd` salta directo de `hcd-verify` a `hcd-close`, dejando cerrar unidades sin revisión de mantenibilidad ni registro de omisión. Eso reabre la acumulación de deuda técnica que `HCD-120` buscaba cortar en origen.

## Alternativa más barata
Dejar el motor sin cambios y reforzar el texto de las skills `hcd-verify` y `hcd-close`. Se descarta porque ya está escrito en ambas skills y aun así el motor emite `next_action: hcd-close` y permite cerrar sin error: las instrucciones en texto no sustituyen una puerta verificable del motor.

## Historias
### US1. El motor dirige al agente a `/hcd-fusion` en el momento exacto
Como persona que trabaja con agentes en HCD, quiero que `mem hcd` emita `next_action` hacia `hcd-fusion` cuando todas las tareas tienen verde y falta la fusión vigente, para que ningún agente se salte la revisión por seguir únicamente `next_action`.
- C-01: Dada una unidad activa cuyas tareas ya tienen al menos un verde (sin tareas `pending`, `failed` ni `unverified` sin verde previo) y sin fusión vigente para su `work_revision`, cuando se consulta `mem hcd show --json` o tras `mem hcd verify`, entonces `next_action.skill` es `hcd-fusion` antes de pedir `verify --stale` o `hcd-close`.
- C-02: Dada una unidad con fusión vigente para su `work_revision` actual, cuando se consulta el motor, entonces avanza normalmente hacia `hcd-verify` (si quedan tareas `stale`) o `hcd-close` (si todo está vigente).

### US2. Puerta verificable antes de cerrar según el carril
Como persona que aprueba cierres HCD, quiero que `mem hcd analyze` y `mem hcd close` validen que la fusión está satisfecha para la `work_revision` vigente y respeten la diferencia entre `full` y `fast`, para que no se cierre una unidad sin informe válido.
- C-03: Dada una unidad en carril `full` sin fusión vigente (o marcada como `omitida`), cuando se ejecuta `mem hcd analyze` o `mem hcd close`, entonces el motor reporta un hallazgo `CRITICAL` de fusión y rechaza el cierre.
- C-04: Dada una unidad en carril `fast`, cuando `## Fusión` cita la `work_revision` vigente con informe o `omitida: <motivo>` no vacío, entonces `mem hcd analyze` y `mem hcd close` permiten cerrar; si falta, cita otra `work_revision` o tiene `Resultado:`/`omitida:` vacío, entonces `analyze` emite hallazgo `CRITICAL` y `close` rechaza el cierre.
- C-05: Dada una unidad que añade la sección `## Fusión`, cuando `ParseUnitDoc` calcula `DefinitionRevision` y `WorkRevision`, entonces ambas revisiones permanecen intactas y no se caduca la evidencia vigente.
- C-06: Dada una unidad ya cerrada (`State == closed`), cuando se consulta `mem hcd show`, entonces sigue en `stage: closed` sin exigir retroactivamente `## Fusión`.

## Aclaraciones
- [x] Q1. ¿fusion entra como nuevo Stage o solo como NextAction + gate en Analyze/Close? → Mantener los 9 stages de ProtocolVersion 2: NextAction emite skill hcd-fusion antes de --stale y close, y Analyze/Close bloquean con CRITICAL si falta
- [x] Q2. ¿La validez de fusión se lee de la sección ## Fusión del documento o requiere un comando del motor con evento en SQLite? → Leer la sección ## Fusión del documento (work_revision vigente + Resultado no vacío), compatible con HCD-121..127
- [x] Q3. ¿La puerta bloquea el cierre en ambos carriles (fast aceptando omitida: motivo, full exigiendo revisión) o solo en full? → En ambos carriles: full exige revisión (rechaza omitida) y fast acepta revisión u omitida: <motivo>

## Slices
### VS-01. Derivación y puerta de fusión en el dominio
Tareas: 1, 2
Criterios: C-01, C-02, C-03, C-04, C-05, C-06

### VS-02. Integración del cierre y pruebas de casos de uso y CLI HCD
Tareas: 3
Criterios: C-01, C-02, C-03, C-04

### VS-03. Sincronización de skills HCD y regresión completa
Tareas: 4, 5
Criterios: C-01, C-02, C-03, C-04, C-05, C-06

## Checklist
- [x] 1. Implementar `SectionFusion`, lectura de `## Fusión` (`FusionSatisfied`) en `domain/hcd_doc.go` y `domain/hcd_stage.go`, y `NextAction()` hacia `hcd-fusion` tras último verde antes de `--stale` y `hcd-close` → go test ./domain -run 'TestHCD131Fusion' -count=1
- [x] 2. Añadir el hallazgo `CRITICAL` de fusión en `HCDState.Analyze()` (`domain/hcd_stage.go`) para `full` y `fast` sin afectar `StageClosed` y ajustar pruebas existentes de `domain/` → go test ./domain -count=1
- [x] 3. Verificar la puerta de fusión en `Close()`, `Show()` y `Verify()` en `application/usecases/` y `adapters/primary/cli/hcd/` actualizando los fixtures de cierre → go test ./application/usecases ./adapters/primary/cli/hcd -count=1
- [x] 4. Actualizar `infrastructure/templates/hcd/{hcd,hcd-verify,hcd-fusion,hcd-close}/SKILL.md` para reflejar la puerta y `next_action` del motor y cubrirlo en `tests/contract/hcd120_fusion_test.go` → go test ./tests/contract -run 'TestHCDFusion' -count=1
- [x] 5. Ejecutar la regresión completa del repositorio (`go vet ./...`, `go test ./...` y `scripts/verify_docs.py`; regresión final sin rojo propio) → go vet ./... && go test ./... && python3 scripts/verify_docs.py

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 05:24 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run 'TestHCD131Fusion' -count=1` (salida 1)
      # mem/domain [mem/domain.test]
      domain/hcd131_fusion_test.go:39:24: sOmitted.FusionSatisfied undefined (type HCDState has no field or method FusionSatisfied)
      domain/hcd131_fusion_test.go:52:27: sValid.FusionSatisfied undefined (type HCDState has no field or method FusionSatisfied)
      domain/hcd131_fusion_test.go:74:26: sEmptyOmit.FusionSatisfied undefined (type HCDState has no field or method FusionSatisfied)
      domain/hcd131_fusion_test.go:81:25: sWrongRev.FusionSatisfied undefined (type HCDState has no field or method FusionSatisfied)
      domain/hcd131_fusion_test.go:91:27: sValid.FusionSatisfied undefined (type HCDState has no field or method FusionSatisfied)
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-22 05:25 -05:00 · tarea 1 · verde · caducada · `go test ./domain -run 'TestHCD131Fusion' -count=1` (salida 0)
      ok  	mem/domain	0.234s
- 2026-12-22 05:25 -05:00 · tarea 2 · rojo observado · caducada · `go test ./domain -count=1` (salida 1)
      --- FAIL: TestHCD064SinPendientesElCierreExigeFrescura (0.00s)
          hcd064_stale_progress_test.go:55: next = {Skill:hcd-fusion Command:show Why:falta la sección «## Fusión» vigente para la revisión 9fe82837cb10; ejecuta /hcd-fusion antes de revalidar con --stale}: sin pendientes debe pedir verify --stale
      --- FAIL: TestHCD131Fusion_AnalyzeGate (0.00s)
          --- FAIL: TestHCD131Fusion_AnalyzeGate/full_missing_and_omitted_are_critical (0.00s)
              hcd131_fusion_test.go:126: full without fusion must report critical FUSION-MISSING: map[CHEAPEST-FILLER:Alternativa más barata:MEDIUM]
          --- FAIL: TestHCD131Fusion_AnalyzeGate/fast_missing_is_critical_and_omitted_with_reason_passes (0.00s)
              hcd131_fusion_test.go:152: fast without fusion must report critical FUSION-MISSING: map[CHEAPEST-FILLER:Alternativa más barata:MEDIUM]
      --- FAIL: TestFullLaneWalksTheWholeCeremony (0.00s)
          hcd_stage_test.go:92: next = {Skill:hcd-fusion Command:show Why:falta la sección «## Fusión» vigente para la revisión 40984fa1e2d8; ejecuta /hcd-fusion antes de cerrar}, want hcd-close
      FAIL
      FAIL	mem/domain	0.423s
      FAIL
- 2026-12-22 05:26 -05:00 · tarea 2 · falló · caducada · `go test ./domain -count=1` (salida 1)
      --- FAIL: TestAnalyzeLenses (0.00s)
          hcd_lens_test.go:107: las lentes no bloquean el cierre: [{Severity:CRITICAL Code:FUSION-MISSING Ref:867311fa5a5d Message:falta la sección «## Fusión» vigente para la revisión 867311fa5a5d} {Severity:MEDIUM Code:TASK-NO-FILE Ref:2 Message:la tarea 2 no nombra el archivo o directorio que toca} {Severity:MEDIUM Code:CHEAPEST-FILLER Ref:Alternativa más barata Message:la «Alternativa más barata» es una negación sin motivo: di qué alternativa se descartó y por qué} {Severity:MEDIUM Code:PATH-MISSING Ref:domain/falta.go Message:la ruta citada domain/falta.go no existe en el repositorio}]
      --- FAIL: TestNormsChangedAfterApproval (0.00s)
          hcd_stage_test.go:335: re-approval did not clear the change: map[CHEAPEST-FILLER:Alternativa más barata:MEDIUM FUSION-MISSING:df74e83d1486:CRITICAL]
      FAIL
      FAIL	mem/domain	0.351s
      FAIL
- 2026-12-22 05:26 -05:00 · tarea 2 · verde · caducada · `go test ./domain -count=1` (salida 0)
      ok  	mem/domain	0.336s
- 2026-12-22 05:26 -05:00 · tarea 3 · rojo observado · caducada · `go test ./application/usecases ./adapters/primary/cli/hcd -count=1` (salida 1)
      ión «## Fusión» vigente para la revisión ddf6bed57f6b} {Severity:MEDIUM Code:CHEAPEST-FILLER Ref:Alternativa más barata Message:la «Alternativa más barata» es una negación sin motivo: di qué alternativa se descartó y por qué} {Severity:MEDIUM Code:PATH-MISSING Ref:falta/nuevo.go Message:la ruta citada falta/nuevo.go no existe en el repositorio}]
      --- FAIL: TestHCDFullCeremonyStepByStep (3.24s)
          hcd_test.go:241: analyze = [{Severity:CRITICAL Code:FUSION-MISSING Ref:c37f11a3c9d0 Message:falta la sección «## Fusión» vigente para la revisión c37f11a3c9d0} {Severity:MEDIUM Code:CHEAPEST-FILLER Ref:Alternativa más barata Message:la «Alternativa más barata» es una negación sin motivo: di qué alternativa se descartó y por qué}] <nil>
      --- FAIL: TestHCDFastFixWithRedGreenAndClose (1.70s)
          hcd_test.go:311: close = {ID:HCD-001 Number:1 Title:Guardado pierde datos Slug:guardado-pierde-datos Kind:fix Lane:fast Why:fix claro State:active Active:true DocPath:hcd/HCD-001-guardado-pierde-datos.md CreatedAt:2026-10-29 00:00:01 +0000 UTC UpdatedAt:2026-10-29 00:00:01 +0000 UTC} action not allowed: analyze tiene hallazgos critical: falta la sección «## Fusión» vigente para la revisión 798b23a52e1b
      --- FAIL: TestHCDConstitutionChangeRequiresReapproval (1.97s)
          hcd_test.go:571: stage = close ({Skill:hcd-fusion Command:show Why:falta la sección «## Fusión» vigente para la revisión 85a09c568a3a; ejecuta /hcd-fusion antes de cerrar}), want close/hcd-close; pending []
      FAIL
      FAIL	mem/application/usecases	82.193s
      --- FAIL: TestEngineJSONFlowAndExitCodes (1.21s)
          execute_test.go:130: close bad quote = 5 {ProtocolVersion:2 OK:false UnitID: Kind: Lane: State: Stage: DocPath: DefinitionRev: WorkRev: Approved:false ConstitutionRev: PlaybookRev: NormsChanged:false Fingerprint: Tasks:[] PendingChecks:[] RedMissing:[] Findings:[] NextAction:{Skill: Command: Why:} Warnings:[] Error:0x7789a598820 Data:map[]}
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	17.656s
      FAIL
- 2026-12-22 05:30 -05:00 · tarea 3 · verde · caducada · `go test ./application/usecases ./adapters/primary/cli/hcd -count=1` (salida 0)
      ok  	mem/application/usecases	85.785s
      ok  	mem/adapters/primary/cli/hcd	19.065s
- 2026-12-22 05:31 -05:00 · tarea 4 · rojo observado · caducada · `go test ./tests/contract -run 'TestHCDFusion' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/ceremonia (0.00s)
              hcd120_fusion_test.go:62: falta "FUSION-MISSING"
              hcd120_fusion_test.go:62: falta "CRITICAL"
      FAIL
      FAIL	mem/tests/contract	0.543s
      FAIL
- 2026-12-22 05:32 -05:00 · tarea 4 · verde · caducada · `go test ./tests/contract -run 'TestHCDFusion' -count=1` (salida 0)
      ok  	mem/tests/contract	0.329s
- 2026-12-22 05:32 -05:00 · tarea 5 · falló · caducada · `go vet ./... && go test ./... && python3 scripts/verify_docs.py` (salida 1)
        ○ opencode.json: no encontrado
        ○ .opencode.json: no encontrado
        ○ .cursor/mcp.json: no encontrado
        ○ .windsurf/mcp_config.json: no encontrado
        ○ .cline/mcp_settings.json: no encontrado
        ○ ~/.codex/config.toml conserva [mcp_servers.gomemory] y los hooks del ciclo de gomemory — son configuración global compartida por todos los proyectos.
        ○ .claude/plugins/gomemory: no encontrado
        ✓ .claude/settings.json: hooks de gomemory removidos
        ✓ .claude/settings.json: permisos de gomemory removidos
        ○ opencode.json: sin permisos de gomemory
        ○ envoltorios nativos: no encontrados
      Resumen:
        ✓ Integración de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstallRemovesPermissionsAndStopHook2228528822/002
        ✓ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestUninstallRemovesPermissionsAndStopHook2228528822/002/.memory
        ✓ Memoria del proyecto (/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/gomemory-test-integration-1273744206/projects/002-4ef43e4d939c9e46)
      FAIL
      FAIL	mem/tests/integration	102.128s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-22 05:37 -05:00 · tarea 5 · verde · caducada · `go vet ./... && go test ./... && python3 scripts/verify_docs.py` (salida 0)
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
      ok  	mem/tests/contract	157.491s
      ok  	mem/tests/integration	94.800s
      ?   	mem/version	[no test files]
      Guías HTML, versiones y enlaces locales correctos.
- 2026-12-22 05:40 -05:00 · tarea 1,2,3,4,5 · verde · vigente · `go vet ./... && go test ./... && python3 scripts/verify_docs.py` (salida 0)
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
      ok  	mem/tests/contract	145.485s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
      Guías HTML, versiones y enlaces locales correctos.

## Siguiente
Cerrada con aprobación sobre la revisión 37951d8f39af.

## Fusión
work_revision: 37951d8f39af
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: sin hallazgos
Revisión del diff de producción (`domain/hcd_doc.go`, `domain/hcd_stage.go`, plantillas `infrastructure/templates/hcd/{hcd,hcd-verify,hcd-fusion,hcd-close}/SKILL.md`):
- Hogar canónico cumplido: `SectionFusion` y `ParseFusion` viven en `domain/hcd_doc.go` reutilizando `stripComments`, `lineValue` e `isPending`; `FusionSatisfied`, `fusionStatus`, `NextAction` y el hallazgo `CRITICAL` (`FUSION-MISSING`/`FUSION-INVALID`) viven en `domain/hcd_stage.go`, sin duplicación en `application/usecases` ni en adaptadores CLI.
- Tamaños bajo umbral: `domain/hcd_doc.go` (703 líneas) y `domain/hcd_stage.go` (675 líneas), ambos por debajo de 1000 líneas (~78 líneas de producción añadidas).
- Radio de impacto (`mem hcd impact --cycles --files domain/hcd_doc.go,domain/hcd_stage.go`): `coverage: complete` (20 pruebas afectadas); `cycles.coverage: unavailable` (`count: 0`, declarado explícitamente).
- Bloqueos presuntos revisados (§16.1 y `HCD-QUALITY-01..07`): sin ramas ad hoc, sin envoltorios de pura indirección, sin casts/opcionales ocultos, derivación pura sin mutaciones multi-paso y sin dependencias nuevas (`HCD-DEPS-01` no aplica).
