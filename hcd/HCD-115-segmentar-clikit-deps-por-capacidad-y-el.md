# Segmentar clikit.Deps por capacidad y eliminar el mapeo espejo Container.ToDeps

ID: HCD-115
Tipo: technical
Carril: fast
Motivo: Refactor estructural puro para reducir acoplamiento de 62 campos nil-ables sin alterar comportamiento

## Intención
Agrupar los 62 campos de adapters/primary/cli/clikit/deps.go en sub-estructuras cohesivas por capacidad (Core, Hooks, Review, Compression, Expand, Socratica, HCD) embebidas en infrastructure.Container para eliminar la copia manual de 54 campos en ToDeps y clarificar dependencias obligatorias frente a opcionales.


## Alcance
Incluido: eliminar la duplicación espejo entre `infrastructure.Container` y `clikit.Deps` embebiendo `clikit.Deps` directamente en `Container`, reducir `Container.ToDeps()` a una copia superficial sin mapeo manual de 58 campos, y segmentar `adapters/primary/cli/clikit/deps.go` en vistas tipadas por capacidad (`CoreDeps`, `HookDeps`, `ReviewDeps`, `CompressionDeps`, `ExpandDeps`, `SocraticaDeps`, `HCDDeps`) documentando contratos obligatorios frente a opcionales.
- `infrastructure/container.go`: embeber `clikit.Deps` en `Container` (conservando solo `db`, `channel`, `settings` e `instinctGlobal` como campos privados del contenedor) y simplificar `ToDeps()` para que derive directamente de `c.Deps` más `TUIProvider`/`TUIProviders`.
- `adapters/primary/cli/clikit/deps.go` y `adapters/primary/cli/clikit/views.go`: ordenar los campos de `Deps` por capacidad con distinción explícita entre obligatorios y opcionales (nil-ables), y exponer vistas estrechas (`Core()`, `Hooks()`, `Review()`, `Compression()`, `Expand()`, `SocraticaView()`, `HCDView()`).
- `infrastructure/container_test.go` (o prueba nueva en `infrastructure/`): probar que `Container.ToDeps()` preserva todas las dependencias cableadas por `NewContainer` sin omisiones silenciosas.
- Normas aplicables: Constitución (`521cfe46f409`) §3 (arquitectura hexagonal), §6 (cohesión sin duplicación estructural), §10 (pruebas deterministas); Playbook (`fd576035ef3f`) `HCD-SOLID-ISP`, `HCD-CLEAN-03` y `HCD-EVIDENCE-01`.

Excluido: reescribir los ~93 archivos de prueba que construyen literales `&Deps{...}` (por eso `clikit.Deps` conserva campos promovibles planos mientras expone vistas estrechas por capacidad) y cambios en `adapters/primary/tui/tui.go` (cubiertos por HCD-116).

## ¿Qué pasa si no lo hacemos?
`infrastructure.Container` duplica 58 campos de `clikit.Deps` y `ToDeps()` los copia uno por uno a mano: cada nueva dependencia obliga a tocar tres sitios y un campo olvidado en `ToDeps()` queda `nil` silenciosamente en tiempo de ejecución; además, los consumidores de `clikit.Deps` no tienen vistas estrechas por capacidad que expresen qué subconjunto necesitan realmente.

## Alternativa más barata
Embeber las 7 sub-estructuras dentro de `clikit.Deps` y reescribir los 93 archivos de prueba que construyen `&Deps{...}`, o dejar `Container` duplicado y añadir un test de reflexión. Embeber `clikit.Deps` en `Container` (1 solo sitio de instanciación) + exponer vistas tipadas en `clikit/views.go` elimina la duplicación en compilación con blast radius mínimo y cero churn en tests.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Ordenar `adapters/primary/cli/clikit/deps.go` por capacidad (obligatorios vs opcionales) y crear `adapters/primary/cli/clikit/views.go` con las vistas tipadas (`CoreDeps`, `HookDeps`, `ReviewDeps`, `CompressionDeps`, `ExpandDeps`, `SocraticaDeps`, `HCDDeps`) y sus pruebas unitarias → `go test ./adapters/primary/cli/clikit/...`
- [x] 2. Embeber `clikit.Deps` en `infrastructure.Container` (`infrastructure/container.go`), eliminar los campos espejo duplicados y reducir `ToDeps()` a copia directa de `c.Deps`, con prueba de paridad en `infrastructure/` → `go test ./infrastructure/...`
- [x] 3. Verificar regresión completa y análisis estático en los paquetes afectados → `go vet ./... && go test ./infrastructure ./adapters/primary/cli/clikit ./adapters/primary/cli/review ./adapters/primary/cli/socratica ./adapters/primary/cli/hcd`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 16:36 -05:00 · tarea 1 · falló · caducada · `go test ./adapters/primary/cli/clikit/...` (salida 1)
      # mem/adapters/primary/cli/clikit [mem/adapters/primary/cli/clikit.test]
      adapters/primary/cli/clikit/views_test.go:43:56: cannot convert "max" (untyped string constant) to type ports.CompressionLevel
      adapters/primary/cli/clikit/views_test.go:60:53: invalid operation: cmp.CompressionLevel != "max" (mismatched types ports.CompressionLevel and untyped string)
      FAIL	mem/adapters/primary/cli/clikit [build failed]
      FAIL
- 2026-12-19 16:37 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli/clikit/...` (salida 0)
      ok  	mem/adapters/primary/cli/clikit	0.378s
- 2026-12-19 16:37 -05:00 · tarea 2 · verde · vigente · `go test ./infrastructure/...` (salida 0)
      ok  	mem/infrastructure	1.636s
- 2026-12-19 16:37 -05:00 · tarea 3 · verde · vigente · `go vet ./... && go test ./infrastructure ./adapters/primary/cli/clikit ./adapters/primary/cli/review ./adapters/primary/cli/socratica ./adapters/primary/cli/hcd` (salida 0)
      ok  	mem/infrastructure	(cached)
      ok  	mem/adapters/primary/cli/clikit	(cached)
      ok  	mem/adapters/primary/cli/review	2.365s
      ok  	mem/adapters/primary/cli/socratica	1.886s
      ok  	mem/adapters/primary/cli/hcd	18.758s

## Siguiente
Cerrada con aprobación sobre la revisión 85bc2ad191eb.
