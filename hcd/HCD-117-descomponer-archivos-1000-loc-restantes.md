# Descomponer archivos >1000 LOC restantes y eliminar imports secundarios en cli/setup

ID: HCD-117
Tipo: technical
Carril: fast
Motivo: Refactor técnico de higiene arquitectónica y modularidad sin cambios funcionales

## Intención
Dividir persistence/review.go (1.698 LOC), domain/rules.go (1.148 LOC), cli/socratica/cmd_socratica.go (1.048 LOC) y usecases/hcd.go (1.014 LOC) en archivos cohesivos por responsabilidad, y retirar los imports directos de adapters/secondary/* desde adapters/primary/cli y adapters/primary/setup delegando su cableado a infrastructure.


## Alcance
Incluido: división de los 4 archivos >1.000 LOC restantes en módulos cohesivos dentro de sus paquetes y reducción de los cruces `primary -> secondary` en `tests/contract/layer_rules_test.go`.
- `adapters/secondary/persistence/review.go` (1.698 LOC) → separar repositorio de revisiones, repositorio de consenso, rondas de corrección y helpers de escaneo/redacción (`review_repo.go`, `consensus_repo.go`, `fix_round_repo.go`, `review_scan.go`).
- `domain/rules.go` (1.148 LOC) → separar el motor/modelo de reglas del análisis de comandos shell y git (`rules.go`, `rules_shell.go`, `rules_git.go`).
- `adapters/primary/cli/socratica/cmd_socratica.go` (1.048 LOC) → separar I/O/paneles y subcomandos (`io.go`, `refine.go`, `history.go`, `status.go`).
- `application/usecases/hcd.go` (1.014 LOC) → separar política Git, verificación y ciclo de vida (`hcd.go`, `hcd_git.go`, `hcd_verify.go`, `hcd_lifecycle.go`), siguiendo el patrón ya existente de `hcd_impact.go` y `hcd_rectify.go`.
- Retirar los cruces directos `primary -> secondary` listados en `primaryToSecondary` de `tests/contract/layer_rules_test.go` donde corresponda mover el cableado al composition root (`infrastructure/container.go`) o a puertos (`application/ports/`), actualizando `TestLayerRules_CodigoDeProduccion`.
- Normas aplicables: Constitución (`521cfe46f409`) §3 (arquitectura hexagonal), §4 (composition root), §10 (pruebas sin regresiones), §16 (estilo Go) y §21 (simplicidad); Playbook (`fd576035ef3f`) `HCD-CLEAN-01`, `HCD-CLEAN-03`, `HCD-SOLID-SRP` y `HCD-SOLID-DIP`.

Excluido: cambios de comportamiento funcional, contratos CLI/MCP, esquemas SQLite o formato de salida; descomposición de `tui.go`, `cmd_hook.go`, `clikit.Deps` o `CreateReview` (cubiertos por HCD-113 a HCD-116); archivos <1.000 LOC (`tui/socratica.go`, `cmd_mcp_setup.go`, `build_context.go`) y reorganización de subpaquetes de `domain/`.

## ¿Qué pasa si no lo hacemos?
Los 4 archivos monolíticos seguirán acumulando responsabilidades distintas (dos puertos en `review.go`, lexer/expansor shell mezclado con modelo de reglas en `domain/rules.go`, I/O y flujos de subcomandos en `cmd_socratica.go`, y todo el ciclo HCD + Git en `usecases/hcd.go`), elevando el coste de lectura, los conflictos de merge y el riesgo de regresiones transversales. Además, las 7 excepciones de `primaryToSecondary` en `tests/contract/layer_rules_test.go` normalizan el acoplamiento directo de `cli` y `setup` a `persistence`, `release` e `i18n`, dificultando pruebas aisladas sin contenedor.

## Alternativa más barata
Partir solo los archivos >1.000 LOC sin tocar las excepciones `primaryToSecondary` de `tests/contract/layer_rules_test.go`. Es más barata en el corto plazo, pero deja intacta la fuga de capa hexagonal (§3) que obliga a mantener 7 excepciones explícitas en la guarda de arquitectura. Dado que `TestLayerRules_CodigoDeProduccion` ya exige retirar cada excepción al eliminar su import, abordar ambos en esta misma unidad cierra la higiene estructural completa con verificación automática.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Dividir `adapters/secondary/persistence/review.go` (1.698 LOC) en `review_repo.go`, `consensus_repo.go`, `fix_round_repo.go` y `review_scan.go` (<1.000 LOC cada uno) → `go test ./adapters/secondary/persistence -run 'Review|Consensus|Fix'`
- [x] 2. Dividir `domain/rules.go` (1.148 LOC) en `rules.go`, `rules_shell.go` y `rules_git.go` (<1.000 LOC cada uno) → `go test ./domain -run 'Rule|Shell|Git|Patch'`
- [x] 3. Dividir `adapters/primary/cli/socratica/cmd_socratica.go` (1.048 LOC) en `cmd_socratica.go`, `io.go`, `refine.go`, `history.go` y `status.go` (<1.000 LOC cada uno) → `go test ./adapters/primary/cli/socratica/...`
- [x] 4. Dividir `application/usecases/hcd.go` (1.014 LOC) en `hcd.go`, `hcd_git.go`, `hcd_verify.go` y `hcd_lifecycle.go` (<1.000 LOC cada uno) → `go test ./application/usecases -run 'HCD|hcd'`
- [x] 5. Retirar los cruces `primary -> secondary` delegables de `adapters/primary/cli` y `adapters/primary/setup` hacia `infrastructure/container.go` / `application/ports/` y actualizar `primaryToSecondary` en `tests/contract/layer_rules_test.go` → `go test ./tests/contract -run '^TestLayerRules'`
- [x] 6. Verificar regresión completa en paquetes afectados y análisis estático → `go vet ./... && go test ./adapters/secondary/persistence ./domain ./adapters/primary/cli/socratica ./application/usecases ./tests/contract`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 16:04 -05:00 · tarea 1 · falló · caducada · `go test ./adapters/secondary/persistence -run 'Review|Consensus|Fix'` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/consensus_repo.go:9:2: "mem/application/ports" imported and not used
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-19 16:04 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/persistence -run 'Review|Consensus|Fix'` (salida 0)
      ok  	mem/adapters/secondary/persistence	1.141s
- 2026-12-19 16:04 -05:00 · tarea 2 · falló · caducada · `go test ./domain -run 'Rule|Shell|Git|Patch'` (salida 1)
      # mem/domain [mem/domain.test]
      domain/rules.go:155:47: undefined: filepath
      domain/rules_git.go:4:2: "path/filepath" imported and not used
      domain/rules_git.go:5:2: "slices" imported and not used
      domain/rules_git.go:123:9: undefined: path
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-19 16:04 -05:00 · tarea 2 · verde · caducada · `go test ./domain -run 'Rule|Shell|Git|Patch'` (salida 0)
      ok  	mem/domain	0.353s
- 2026-12-19 16:05 -05:00 · tarea 3 · falló · caducada · `go test ./adapters/primary/cli/socratica/...` (salida 1)
      # mem/adapters/primary/cli/socratica [mem/adapters/primary/cli/socratica.test]
      adapters/primary/cli/socratica/cmd_socratica.go:8:2: "io" imported and not used
      adapters/primary/cli/socratica/cmd_socratica.go:107:12: undefined: ports
      adapters/primary/cli/socratica/history.go:77:113: undefined: usecases
      adapters/primary/cli/socratica/refine.go:7:2: "io" imported and not used
      adapters/primary/cli/socratica/refine.go:34:15: undefined: clikit
      adapters/primary/cli/socratica/refine.go:101:9: undefined: clikit
      adapters/primary/cli/socratica/refine.go:138:16: undefined: clikit
      adapters/primary/cli/socratica/refine.go:489:22: undefined: ports
      adapters/primary/cli/socratica/status.go:133:40: undefined: usecases
      adapters/primary/cli/socratica/status.go:152:32: undefined: usecases
      adapters/primary/cli/socratica/refine.go:7:2: too many errors
      FAIL	mem/adapters/primary/cli/socratica [build failed]
      FAIL
- 2026-12-19 16:05 -05:00 · tarea 3 · falló · caducada · `go test ./adapters/primary/cli/socratica/...` (salida 1)
      # mem/adapters/primary/cli/socratica [mem/adapters/primary/cli/socratica.test]
      adapters/primary/cli/socratica/status.go:4:2: "encoding/json" imported and not used
      adapters/primary/cli/socratica/status.go:5:2: "fmt" imported and not used
      adapters/primary/cli/socratica/status.go:6:2: "strings" imported and not used
      FAIL	mem/adapters/primary/cli/socratica [build failed]
      FAIL
- 2026-12-19 16:05 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli/socratica/...` (salida 0)
      ok  	mem/adapters/primary/cli/socratica	1.967s
- 2026-12-19 16:06 -05:00 · tarea 4 · falló · caducada · `go test ./application/usecases -run 'HCD|hcd'` (salida 1)
      # mem/application/usecases [mem/application/usecases.test]
      application/usecases/hcd.go:286:5: undefined: errors
      application/usecases/hcd_lifecycle.go:210:33: undefined: ports
      application/usecases/hcd_lifecycle.go:258:33: undefined: ports
      application/usecases/hcd_lifecycle.go:303:31: undefined: ports
      application/usecases/hcd_git.go:5:2: "fmt" imported and not used
      application/usecases/hcd_verify.go:5:2: "errors" imported and not used
      FAIL	mem/application/usecases [build failed]
      FAIL
- 2026-12-19 16:07 -05:00 · tarea 4 · verde · caducada · `go test ./application/usecases -run 'HCD|hcd'` (salida 0)
      ok  	mem/application/usecases	75.000s
- 2026-12-19 16:10 -05:00 · tarea 5 · rojo observado · caducada · `go test ./tests/contract -run '^TestLayerRules'` (salida 1)
      --- FAIL: TestLayerRules_CodigoDeProduccion (0.03s)
          layer_rules_test.go:43: L3: adapters/primary/cli importa adapters/secondary/release (justifícalo en primaryToSecondary o usa un port)
          layer_rules_test.go:43: L3: adapters/primary/setup importa adapters/secondary/persistence (justifícalo en primaryToSecondary o usa un port)
      FAIL
      FAIL	mem/tests/contract	0.786s
      FAIL
- 2026-12-19 16:11 -05:00 · tarea 5 · falló · caducada · `go test ./tests/contract -run '^TestLayerRules'` (salida 1)
      # mem/adapters/primary/cli
      adapters/primary/cli/cmd_update_check.go:39:9: cannot use unavailableReleasePort{} (value of struct type unavailableReleasePort) as ports.ReleasePort value in return statement: unavailableReleasePort does not implement ports.ReleasePort (missing method Checksum)
      FAIL	mem/tests/contract [build failed]
      FAIL
- 2026-12-19 16:11 -05:00 · tarea 5 · verde · vigente · `go test ./tests/contract -run '^TestLayerRules'` (salida 0)
      ok  	mem/tests/contract	0.495s
- 2026-12-19 16:11 -05:00 · tarea 6 · verde · vigente · `go vet ./... && go test ./adapters/secondary/persistence ./domain ./adapters/primary/cli/socratica ./application/usecases ./tests/contract ./adapters/primary/setup ./infrastructure` (salida 0)
      ok  	mem/adapters/secondary/persistence	26.854s
      ok  	mem/domain	0.408s
      ok  	mem/adapters/primary/cli/socratica	2.133s
      ok  	mem/application/usecases	84.993s
      ok  	mem/tests/contract	140.046s
      ok  	mem/adapters/primary/setup	7.276s
      ok  	mem/infrastructure	1.904s
- 2026-12-19 16:14 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/persistence -run 'Review|Consensus|Fix'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.665s
- 2026-12-19 16:14 -05:00 · tarea 2 · verde · vigente · `go test ./domain -run 'Rule|Shell|Git|Patch'` (salida 0)
      ok  	mem/domain	(cached)
- 2026-12-19 16:14 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli/socratica/...` (salida 0)
      ok  	mem/adapters/primary/cli/socratica	(cached)
- 2026-12-19 16:14 -05:00 · tarea 4 · verde · vigente · `go test ./application/usecases -run 'HCD|hcd'` (salida 0)
      ok  	mem/application/usecases	(cached)

## Siguiente
Cerrada con aprobación sobre la revisión 0f18dee55ddf.
