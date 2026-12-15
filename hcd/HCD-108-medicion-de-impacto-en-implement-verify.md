# Medición de impacto en implement, verify y analyze vía CodeGraph con respaldo Go

ID: HCD-108
Tipo: evolution
Carril: fast
Motivo: Permitir a todos los agentes medir tests afectados, impacto de símbolos y ciclos en implement, verify y analyze sin depender de prompts manuales ni inventar pruebas

## Intención
Medir impacto estructural (archivos de test afectados, impacto por símbolo y ciclos de importación) en las etapas implement, verify y analyze mediante mem hcd impact y data.impact en analyze, usando CodeGraph como fuente principal y el grafo Go interno como respaldo con cobertura declarada.


## Alcance
Incluido: tipos de dominio de impacto (`domain/code_impact.go`), puerto `CodeImpactAnalyzer` (`application/ports/code_impact.go`), `ChangedFiles` de solo lectura en `HCDWorkspace` (`adapters/secondary/hcdfiles/workspace.go`), adaptador `codegraphcli` para `affected`/`impact`/`cycles`, respaldo Go sobre `CodeGraphRepository`, `HCD.Impact` y enriquecimiento no bloqueante `data.impact` + hallazgo informativo `MEDIUM` `IMPORT-CYCLES` en `HCD.Analyze`, cableado en `infrastructure/container.go`, CLI `mem hcd impact`, y actualización de skills `hcd-implement`, `hcd-verify` y `hcd-analyze`.
Excluido: nueva tool MCP `code_impact` (solo CLI HCD por decisión aprobada), cambios en `editContextFor`/HCD-028 (presupuesto 150 ms), y cambios en `pi-gomemory` (P6–P7).

## ¿Qué pasa si no lo hacemos?
Los agentes en `implement` y `verify` siguen dependiendo de prompts manuales o de ejecutar toda la suite para adivinar qué pruebas cubren los archivos editados, y `mem hcd analyze` no reporta ni tests afectados ni ciclos de importación aunque `codegraph` ya esté indexado en el proyecto.

## Alternativa más barata
Pedir en los prompts de las skills que el agente invoque a mano `codegraph affected`, `codegraph impact` y `codegraph cycles` por shell. Se descarta porque obliga a recordar flags distintos por subcomando (`-p` vs posicional, `-d 1` vs `-d 5`, `exit 1` en `cycles`), carece de respaldo en proyectos Go sin `codegraph` y no integra `data.impact` ni `IMPORT-CYCLES` en `mem hcd analyze`.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Tipos de dominio y agrupador de tests sugeridos (domain/code_impact.go) → go test ./domain -run 'TestHCD108'
- [x] 2. Puerto CodeImpactAnalyzer y ChangedFiles en HCDWorkspace → go test ./adapters/secondary/hcdfiles -run 'TestHCD108'
- [x] 3. Adaptador codegraphcli para affected, impact y cycles → go test ./adapters/secondary/codegraph/codegraphcli -run 'TestHCD108'
- [x] 4. Respaldo Go sobre CodeGraphRepository cuando codegraph no está disponible → go test ./application/usecases -run 'TestHCD108Fallback'
- [x] 5. Caso de uso HCD.Impact, hallazgo MEDIUM IMPORT-CYCLES en HCD.Analyze y cableado en container.go → go test ./application/usecases ./infrastructure -run 'TestHCD108'
- [x] 6. Subcomando CLI mem hcd impact y salida data.impact en analyze → go test ./adapters/primary/cli/hcd -run 'TestHCD108'
- [x] 7. Actualizar skills hcd-implement, hcd-verify y hcd-analyze para usar mem hcd impact → go test ./tests/contract -run 'TestHCD108|TestHCD107SkillsProtocol|TestSkillSources'
- [x] 8. Regresión completa y verificación en vivo del binario (tarea final de regresión, sin rojo previo) → go vet ./... && go test ./domain/... ./application/... ./adapters/primary/cli/... ./adapters/secondary/codegraph/... ./adapters/secondary/hcdfiles/... ./tests/contract/...

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-14 19:44 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run 'TestHCD108'` (salida 1)
      # mem/domain [mem/domain.test]
      domain/hcd108_code_impact_test.go:9:9: undefined: SuggestTestCommands
      domain/hcd108_code_impact_test.go:22:9: undefined: SuggestTestCommands
      domain/hcd108_code_impact_test.go:37:12: undefined: SuggestTestCommands
      domain/hcd108_code_impact_test.go:43:29: undefined: CapImpactList
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-14 19:45 -05:00 · tarea 1 · verde · caducada · `go test ./domain -run 'TestHCD108'` (salida 0)
      ok  	mem/domain	0.288s
- 2026-12-14 19:45 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/hcdfiles -run 'TestHCD108'` (salida 1)
      # mem/adapters/secondary/hcdfiles [mem/adapters/secondary/hcdfiles.test]
      adapters/secondary/hcdfiles/hcd108_changed_files_test.go:15:19: undefined: ports.HCDChangedFilesReader
      adapters/secondary/hcdfiles/hcd108_changed_files_test.go:64:16: w.ChangedFiles undefined (type Workspace has no field or method ChangedFiles)
      FAIL	mem/adapters/secondary/hcdfiles [build failed]
      FAIL
- 2026-12-14 19:46 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/hcdfiles -run 'TestHCD108'` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	0.329s
- 2026-12-14 19:46 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run 'TestHCD108'` (salida 1)
      # mem/adapters/secondary/codegraph/codegraphcli [mem/adapters/secondary/codegraph/codegraphcli.test]
      adapters/secondary/codegraph/codegraphcli/hcd108_impact_test.go:57:42: cannot use New(root, filepath.Join(root, ".memory"), bin) (value of type *Provider) as ports.CodeImpactAnalyzer value in variable declaration: *Provider does not implement ports.CodeImpactAnalyzer (missing method AffectedTests)
      FAIL	mem/adapters/secondary/codegraph/codegraphcli [build failed]
      FAIL
- 2026-12-14 19:47 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run 'TestHCD108'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	0.419s
- 2026-12-14 19:47 -05:00 · tarea 4 · rojo observado · caducada · `go test ./application/usecases -run 'TestHCD108Fallback'` (salida 1)
      # mem/application/usecases [mem/application/usecases.test]
      application/usecases/hcd108_impact_fallback_test.go:49:84: unknown field FilePath in struct literal of type domain.CodeNode
      application/usecases/hcd108_impact_fallback_test.go:53:65: unknown field FilePath in struct literal of type domain.CodeNode
      application/usecases/hcd108_impact_fallback_test.go:54:65: unknown field FilePath in struct literal of type domain.CodeNode
      application/usecases/hcd108_impact_fallback_test.go:59:14: undefined: NewCompositeImpactAnalyzer
      application/usecases/hcd108_impact_fallback_test.go:61:3: undefined: NewGoGraphImpactAnalyzer
      application/usecases/hcd108_impact_fallback_test.go:97:14: undefined: NewGoGraphImpactAnalyzer
      FAIL	mem/application/usecases [build failed]
      FAIL
- 2026-12-14 19:48 -05:00 · tarea 4 · verde · caducada · `go test ./application/usecases -run 'TestHCD108Fallback'` (salida 0)
      ok  	mem/application/usecases	0.347s
- 2026-12-14 19:49 -05:00 · tarea 5 · rojo observado · caducada · `go test ./application/usecases ./infrastructure -run 'TestHCD108'` (salida 1)
      # mem/infrastructure
      found packages main (container.go) and infrastructure (hcd108_impact_wiring_test.go) in /Users/josegomezj/home/rcw/gomemory/infrastructure
      FAIL	mem/infrastructure [setup failed]
      # mem/application/usecases_test [mem/application/usecases.test]
      application/usecases/hcd108_impact_test.go:31:9: cannot use domain.KindEvolution (constant "evolution" of string type domain.Kind) as string value in struct literal
      application/usecases/hcd108_impact_test.go:31:37: cannot use domain.LaneFast (constant "fast" of string type domain.Lane) as string value in struct literal
      application/usecases/hcd108_impact_test.go:38:9: env.uc.ConfigureImpactAnalyzer undefined (type *usecases.HCD has no field or method ConfigureImpactAnalyzer)
      application/usecases/hcd108_impact_test.go:63:24: env.uc.Impact undefined (type *usecases.HCD has no field or method Impact)
      application/usecases/hcd108_impact_test.go:63:45: undefined: usecases.HCDImpactInput
      application/usecases/hcd108_impact_test.go:84:12: anView.Impact undefined (type usecases.HCDView has no field or method Impact)
      application/usecases/hcd108_impact_test.go:85:67: anView.Impact undefined (type usecases.HCDView has no field or method Impact)
      FAIL	mem/application/usecases [build failed]
      FAIL
- 2026-12-14 19:50 -05:00 · tarea 5 · verde · caducada · `go test ./application/usecases ./infrastructure -run 'TestHCD108'` (salida 0)
      ok  	mem/application/usecases	0.962s
      ok  	mem/infrastructure	0.422s
- 2026-12-14 19:51 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/cli/hcd -run 'TestHCD108'` (salida 1)
      # mem/adapters/primary/cli/hcd [mem/adapters/primary/cli/hcd.test]
      adapters/primary/cli/hcd/hcd108_impact_cli_test.go:47:10: assignment mismatch: 1 variable but newDeps returns 2 values
      FAIL	mem/adapters/primary/cli/hcd [build failed]
      FAIL
- 2026-12-14 19:51 -05:00 · tarea 6 · falló · caducada · `go test ./adapters/primary/cli/hcd -run 'TestHCD108'` (salida 1)
      --- FAIL: TestHCD108CLI_ImpactAndAnalyzeJSON (0.96s)
          hcd108_impact_cli_test.go:106: expected MEDIUM IMPORT-CYCLES finding, got [{Severity:CRITICAL Code:DOC-MISSING Ref:Intención Message:falta la sección «Intención»} {Severity:CRITICAL Code:DOC-MISSING Ref:¿Qué pasa si no lo hacemos? Message:falta la sección «¿Qué pasa si no lo hacemos?»} {Severity:CRITICAL Code:DOC-MISSING Ref:Alternativa más barata Message:falta la sección «Alternativa más barata»} {Severity:CRITICAL Code:DOC-MISSING Ref:Alcance.Incluido Message:falta «Incluido» en el alcance} {Severity:CRITICAL Code:DOC-MISSING Ref:Alcance.Excluido Message:falta «Excluido» en el alcance} {Severity:MEDIUM Code:IMPORT-CYCLES Ref:1 Message:se detectaron 1 ciclo(s) de importación en el proyecto}]
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	1.335s
      FAIL
- 2026-12-14 19:51 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/cli/hcd -run 'TestHCD108'` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	1.095s
- 2026-12-14 19:52 -05:00 · tarea 7 · rojo observado · caducada · `go test ./tests/contract -run 'TestHCD108|TestHCD107SkillsProtocol|TestSkillSources'` (salida 1)
      # mem/tests/contract
      found packages main (acr_skill_followup_test.go) and contract (hcd108_impact_skills_test.go) in /Users/josegomezj/home/rcw/gomemory/tests/contract
      FAIL	mem/tests/contract [setup failed]
      FAIL
- 2026-12-14 19:52 -05:00 · tarea 7 · verde · vigente · `go test ./tests/contract -run 'TestHCD108|TestHCD107SkillsProtocol|TestSkillSources'` (salida 0)
      ok  	mem/tests/contract	0.342s
- 2026-12-14 19:52 -05:00 · tarea 8 · verde · vigente · `go vet ./... && go test ./domain/... ./application/... ./adapters/primary/cli/... ./adapters/secondary/codegraph/... ./adapters/secondary/hcdfiles/... ./tests/contract/...` (salida 0)
      ok  	mem/domain	0.398s
      ok  	mem/domain/i18n	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	96.898s
      ok  	mem/adapters/primary/cli	36.181s
      ok  	mem/adapters/primary/cli/clikit	0.200s
      ok  	mem/adapters/primary/cli/hcd	24.245s
      ok  	mem/adapters/primary/cli/review	3.750s
      ok  	mem/adapters/primary/cli/socratica	2.724s
      ok  	mem/adapters/secondary/codegraph	0.164s
      ok  	mem/adapters/secondary/codegraph/codegraphcli	4.793s
      ok  	mem/adapters/secondary/hcdfiles	11.365s
      ok  	mem/tests/contract	146.927s
- 2026-12-14 19:55 -05:00 · tarea 1 · verde · vigente · `go test ./domain -run 'TestHCD108'` (salida 0)
      ok  	mem/domain	(cached)
- 2026-12-14 19:55 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/hcdfiles -run 'TestHCD108'` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
- 2026-12-14 19:55 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/codegraph/codegraphcli -run 'TestHCD108'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	(cached)
- 2026-12-14 19:55 -05:00 · tarea 4 · verde · vigente · `go test ./application/usecases -run 'TestHCD108Fallback'` (salida 0)
      ok  	mem/application/usecases	0.250s
- 2026-12-14 19:55 -05:00 · tarea 5 · verde · vigente · `go test ./application/usecases ./infrastructure -run 'TestHCD108'` (salida 0)
      ok  	mem/application/usecases	(cached)
      ok  	mem/infrastructure	0.552s
- 2026-12-14 19:55 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/cli/hcd -run 'TestHCD108'` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	(cached)

## Siguiente
Cerrada con aprobación sobre la revisión 50570d61d33f.
