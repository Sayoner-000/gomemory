# Cierre de hallazgos ACR+ADM v2.73.0: consultas codegraph de solo lectura y salida acotada en verify

ID: HCD-109
Tipo: fix
Carril: fast
Motivo: Dos fixes acotados con reproducción y evidencia en docs/audits/2026-12-14-acr-adm-project.md

## Intención
Cerrar los dos hallazgos confirmados de severidad media del informe ACR+ADM de v2.73.0 (`docs/audits/2026-12-14-acr-adm-project.md`):
- **H-01**: evitar mutaciones del índice `codegraph` (`sync` / `MaybeRefresh`) desde consultas declaradas de solo lectura (`application/ports/code_impact.go`, HCD-108), que además cortan el `sync` con `queryTimeout=3s` y `WaitDelay=200ms`.
- **H-02**: acotar la memoria retenida por `Workspace.Run` (`adapters/secondary/hcdfiles/workspace.go`) durante `mem hcd verify` usando un buffer acotado con cancelación y protección concurrente, preservando `ProtectText` antes de `tail` (HCD-043) y la terminación del árbol de procesos (HCD-045).

Normas aplicables: Constitución (`521cfe46f409`) §1.2 (Go stdlib y `context.Context`), §3 (contratos de ports), §8 (resiliencia y timeouts), §10 (pruebas deterministas), §21 (causa raíz y fallo rápido); Playbook (`fd576035ef3f`) HCD-DEF-01, HCD-TDD-01, HCD-EVIDENCE-01 y HCD-SOLID-LSP.
Antecedentes citados: HCD-096 (`ensureRelationsReady` con `sync` en consultas de relaciones), HCD-108 (contrato de solo lectura en impacto), HCD-043 (`ProtectText` antes de recortar) y HCD-045 (terminación de descendientes y `WaitDelay`).

## Reproducción
- **H-01**: con un binario `codegraph` espía que responde `status --json` con `pending_changes > 0` y registra su `argv`, invocar `Provider.AffectedTests` / `Provider.Cycles` (o `mem hcd analyze --json`) ejecuta `codegraph sync -q <root>` en lugar de informar `stale=true` sin mutar el índice.
- **H-02**: ejecutar `Workspace.Run` con un comando que escribe más de 8 MiB en stdout/stderr (p. ej. 12 MiB); hoy acumula toda la salida sin límite en `bytes.Buffer` antes de recortar con `tail`, en lugar de cancelar y fallar cerrado con consumo acotado.

## Alcance
Incluido: adaptador `adapters/secondary/codegraph/codegraphcli/relations.go` (y `impact.go` según Q1) con pruebas en `relations_test.go` y `tests/contract/hcd108_impact_test.go`; adaptador `adapters/secondary/hcdfiles/workspace.go` con pruebas en `workspace_test.go` bajo `-race`.
Excluido: mantenimiento explícito de codegraph (`mem code-refresh`, hooks de indexado), instalación de herramientas externas (`govulncheck`, `staticcheck`, `gitleaks`) y gestión git/release (`gitlab-release`).

## ¿Qué pasa si no lo hacemos?
- **H-01**: una consulta de análisis o impacto puede truncar un `codegraph sync` a los 3 s en mitad de la escritura y corromper o dejar inconsistente el índice local, además de violar el contrato de solo lectura de `ports.CodeImpactAnalyzer`.
- **H-02**: una comprobación ruidosa en `mem hcd verify` (hasta 10 min) puede agotar la memoria del proceso `mem` (OOM) y perder la evidencia y el estado de la sesión.

## Alternativa más barata
- Para H-01, subir el timeout del `sync` no resuelve la violación del contrato de solo lectura ni el efecto secundario invisible en una consulta.
- Para H-02, reducir `defaultTimeout` rompería suites legítimas lentas (`go test ./...`) y seguiría permitiendo OOM en pocos segundos con salida rápida. Corregir ambos puntos en sus adaptadores es la solución más pequeña y directa.


## Aclaraciones
- [x] Q1. En H-01, ¿retiramos 'sync' y MaybeRefresh de TODAS las consultas de codegraphcli (SearchSymbols, SymbolDetails, AffectedTests, Cycles, SymbolImpact — actualizando la decisión de HCD-096), o solo de las rutas de impacto (CodeImpactAnalyzer) manteniendo sync en SearchSymbols/SymbolDetails? → Solo lectura en todas las consultas: retirar 'sync' de allowedQuerySubcommands y no ejecutar sync ni MaybeRefresh desde ensureRelationsReady; si pending() > 0 devolver stale=true con aviso (actualiza HCD-096)

## Checklist
- [x] 1. H-01: retirar `sync` de `allowedQuerySubcommands` y hacer `ensureRelationsReady` estrictamente de solo lectura (devuelve `stale=true` con aviso si `pending() > 0`, sin `sync` ni `MaybeRefresh`) → `go test -race -v ./adapters/secondary/codegraph/codegraphcli/... -run 'TestHCD096|TestHCD108|TestHCD109'`
- [x] 2. H-02: acotar la salida de `Workspace.Run` a `maxRunOutput` (8 MiB) con buffer concurrent-safe, cancelación del árbol y fallo cerrado, conservando `ProtectText` antes de `tail` → `go test -race -v ./adapters/secondary/hcdfiles/... -run 'TestRun'`
- [x] 3. Regresión final de paquetes afectados (sin rojo: valida estabilidad global) → `go test -race ./adapters/secondary/codegraph/... ./adapters/secondary/hcdfiles/... ./application/usecases/...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-14 21:51 -05:00 · tarea 1 · rojo observado · caducada · `go test -race -v ./adapters/secondary/codegraph/codegraphcli/... -run 'TestHCD096|TestHCD108|TestHCD109'` (salida 1)
      === RUN   TestHCD108CodeGraphImpact_AffectedImpactAndCycles
      --- PASS: TestHCD108CodeGraphImpact_AffectedImpactAndCycles (0.15s)
      === RUN   TestHCD109CodeGraphImpact_ReadOnlyNoSyncOnPending
          hcd108_impact_test.go:123: AffectedTests esperaba Stale=true y aviso, obtenido Stale=true Warning="Aviso: la sincronización de codegraph no completó a tiempo; las relaciones pueden estar desfasadas."
      --- FAIL: TestHCD109CodeGraphImpact_ReadOnlyNoSyncOnPending (0.12s)
      === RUN   TestHCD096RelacionesListaBlanca
      --- PASS: TestHCD096RelacionesListaBlanca (0.14s)
      === RUN   TestHCD096RelacionesPlazoYSync
          relations_test.go:108: esperado Stale=true y aviso de cambios pendientes, obtenido Stale=true Warning="Aviso: la sincronización de codegraph no completó a tiempo; las relaciones pueden estar desfasadas."
      --- FAIL: TestHCD096RelacionesPlazoYSync (0.16s)
      === RUN   TestHCD096RelacionesSaltoInterfaz
      --- PASS: TestHCD096RelacionesSaltoInterfaz (0.23s)
      FAIL
      FAIL	mem/adapters/secondary/codegraph/codegraphcli	1.136s
      FAIL
- 2026-12-14 21:52 -05:00 · tarea 1 · verde · caducada · `go test -race -v ./adapters/secondary/codegraph/codegraphcli/... -run 'TestHCD096|TestHCD108|TestHCD109'` (salida 0)
      === RUN   TestHCD108CodeGraphImpact_AffectedImpactAndCycles
      --- PASS: TestHCD108CodeGraphImpact_AffectedImpactAndCycles (0.19s)
      === RUN   TestHCD109CodeGraphImpact_ReadOnlyNoSyncOnPending
      --- PASS: TestHCD109CodeGraphImpact_ReadOnlyNoSyncOnPending (0.13s)
      === RUN   TestHCD096RelacionesListaBlanca
      --- PASS: TestHCD096RelacionesListaBlanca (0.15s)
      === RUN   TestHCD096RelacionesPlazoYSync
      --- PASS: TestHCD096RelacionesPlazoYSync (0.13s)
      === RUN   TestHCD096RelacionesSaltoInterfaz
      --- PASS: TestHCD096RelacionesSaltoInterfaz (0.20s)
      PASS
      ok  	mem/adapters/secondary/codegraph/codegraphcli	1.969s
- 2026-12-14 21:52 -05:00 · tarea 2 · rojo observado · caducada · `go test -race -v ./adapters/secondary/hcdfiles/... -run 'TestRun'` (salida 1)
      === RUN   TestRunReportsExitCodeAndTail
      --- PASS: TestRunReportsExitCodeAndTail (0.02s)
      === RUN   TestRunProtegeLaSalidaAntesDeRecortar
      === RUN   TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_2000_bytes
      === RUN   TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_20_líneas
      --- PASS: TestRunProtegeLaSalidaAntesDeRecortar (0.02s)
          --- PASS: TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_2000_bytes (0.01s)
          --- PASS: TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_20_líneas (0.01s)
      === RUN   TestRunTerminaLosDescendientesAlVencerElPlazo
      --- PASS: TestRunTerminaLosDescendientesAlVencerElPlazo (2.50s)
      === RUN   TestRunAcotaSalidaYCancelacion
          workspace_test.go:231: esperado error por salida excedida, obtenido code=0 len(out)=2000 err=nil
      --- FAIL: TestRunAcotaSalidaYCancelacion (0.56s)
      FAIL
      FAIL	mem/adapters/secondary/hcdfiles	3.294s
      FAIL
- 2026-12-14 21:53 -05:00 · tarea 2 · verde · vigente · `go test -race -v ./adapters/secondary/hcdfiles/... -run 'TestRun'` (salida 0)
      === RUN   TestRunReportsExitCodeAndTail
      --- PASS: TestRunReportsExitCodeAndTail (0.03s)
      === RUN   TestRunProtegeLaSalidaAntesDeRecortar
      === RUN   TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_20_líneas
      === RUN   TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_2000_bytes
      --- PASS: TestRunProtegeLaSalidaAntesDeRecortar (0.03s)
          --- PASS: TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_20_líneas (0.02s)
          --- PASS: TestRunProtegeLaSalidaAntesDeRecortar/apertura_a_más_de_2000_bytes (0.01s)
      === RUN   TestRunTerminaLosDescendientesAlVencerElPlazo
      --- PASS: TestRunTerminaLosDescendientesAlVencerElPlazo (2.50s)
      === RUN   TestRunAcotaSalidaYCancelacion
      --- PASS: TestRunAcotaSalidaYCancelacion (0.30s)
      PASS
      ok  	mem/adapters/secondary/hcdfiles	4.068s
- 2026-12-14 21:53 -05:00 · tarea 3 · verde · vigente · `go test -race ./adapters/secondary/codegraph/... ./adapters/secondary/hcdfiles/... ./application/usecases/...` (salida 0)
      ok  	mem/adapters/secondary/codegraph	1.198s
      ok  	mem/adapters/secondary/codegraph/codegraphcli	2.614s
      ok  	mem/adapters/secondary/hcdfiles	9.471s
      ok  	mem/application/usecases	232.441s
- 2026-12-14 21:57 -05:00 · tarea 1 · verde · vigente · `go test -race -v ./adapters/secondary/codegraph/codegraphcli/... -run 'TestHCD096|TestHCD108|TestHCD109'` (salida 0)
      === RUN   TestHCD108CodeGraphImpact_AffectedImpactAndCycles
      --- PASS: TestHCD108CodeGraphImpact_AffectedImpactAndCycles (0.19s)
      === RUN   TestHCD109CodeGraphImpact_ReadOnlyNoSyncOnPending
      --- PASS: TestHCD109CodeGraphImpact_ReadOnlyNoSyncOnPending (0.13s)
      === RUN   TestHCD096RelacionesListaBlanca
      --- PASS: TestHCD096RelacionesListaBlanca (0.15s)
      === RUN   TestHCD096RelacionesPlazoYSync
      --- PASS: TestHCD096RelacionesPlazoYSync (0.13s)
      === RUN   TestHCD096RelacionesSaltoInterfaz
      --- PASS: TestHCD096RelacionesSaltoInterfaz (0.20s)
      PASS
      ok  	mem/adapters/secondary/codegraph/codegraphcli	(cached)

## Siguiente
Cerrada con aprobación sobre la revisión c8aebc0e28f4.
