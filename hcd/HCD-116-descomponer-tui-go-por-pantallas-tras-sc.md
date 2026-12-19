# Descomponer tui.go por pantallas tras screenModel y simplificar tui.Run

ID: HCD-116
Tipo: technical
Carril: fast
Motivo: Refactor técnico de mantenibilidad que extiende el patrón ya usado en socraticaState y specificationState

## Intención
Extraer las ~13 pantallas planas de adapters/primary/tui/tui.go (2.772 LOC) a módulos independientes detrás de una interfaz screenModel (Update, View, Resize), eliminar el bucle manual de 11 inputs en WindowSizeMsg y sustituir la firma de 8 argumentos + UsageDeps de tui.Run por un struct Config.


## Alcance
Incluido: descomponer `adapters/primary/tui/tui.go` (2.772 LOC) en módulos cohesivos por pantalla (<650 LOC cada uno) detrás de un registro/interfaz `screenModel` para el despacho de `Update` y `View`, centralizar el redimensionado de inputs, y sustituir la firma de 8 argumentos de `tui.Run` por `tui.Run(cfg Config)`.
- `adapters/primary/tui/tui.go`: introducir `Config` (que absorbe `UsageDeps`), `tui.Run(cfg Config)`, `initialModel(cfg Config)`, la interfaz `screenModel` con despacho tabular para `Update`/`View` (eliminando la cadena de 14 `if m.screen == ...`), y la centralización del redimensionado de inputs.
- `adapters/primary/tui/screen_list.go`: pantallas de listado, filtro, borrado y detalle de memoria.
- `adapters/primary/tui/screen_save.go`: formulario de guardado manual y foco de campos.
- `adapters/primary/tui/screen_maintenance.go`: mantenimiento, purga y confirmación de borrado.
- `adapters/primary/tui/screen_config.go`: configuración, edición de ajustes, reindexado de grafos externos, exportación e importación.
- `adapters/primary/tui/screen_optimize.go`: detección de duplicados, detalle de grupo y compactación individual/masiva.
- Callers de `tui.Run`: actualizar `adapters/primary/cli/cli.go`, `infrastructure/container.go` y `adapters/primary/tui/tui_model_coverage_test.go`.
- Normas aplicables: Constitución (`521cfe46f409`) §3 (arquitectura hexagonal), §6 (cohesión y límites de tamaño), §10 (pruebas deterministas); Playbook (`fd576035ef3f`) `HCD-CLEAN-03` y `HCD-EVIDENCE-01`.

Excluido: cambios visuales, nuevos atajos de teclado o modificaciones a `adapters/primary/tui/socratica.go`, `adapters/primary/tui/specification.go`, `adapters/primary/tui/tui_docs.go`, `adapters/primary/tui/tui_usage.go` y `adapters/primary/tui/styles.go`.

## ¿Qué pasa si no lo hacemos?
`adapters/primary/tui/tui.go` concentra 2.772 LOC con 14 ramas manuales de `if m.screen == ...` duplicadas en `Update` y `renderView`, una firma `tui.Run` de 8 argumentos posicionales + `UsageDeps`, y una mezcla de lógica de 6 dominios de pantalla en un solo archivo, haciendo cualquier cambio de UI propenso a regresiones cruzadas.

## Alternativa más barata
Trocear solo las funciones `*View()` a un archivo `views.go` sin separar cada pantalla ni simplificar `tui.Run`. Separar por pantalla (`update*` + `*View` juntos en su archivo), unificar el despacho tras `screenModel` y cambiar `tui.Run` a `Config` (solo 2 callers) elimina el problema estructural con bajo riesgo.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Introducir `Config`, `tui.Run(cfg Config)`, `screenModel` y despacho tabular de pantallas en `adapters/primary/tui/tui.go`, actualizando los callers `adapters/primary/cli/cli.go`, `infrastructure/container.go` y `adapters/primary/tui/tui_model_coverage_test.go`, con prueba unitaria de registro de pantallas → `go test ./adapters/primary/tui -run 'TestScreenRegistry|TestInitialModel'`
- [x] 2. Extraer listado/detalle a `adapters/primary/tui/screen_list.go`, guardado a `adapters/primary/tui/screen_save.go` y mantenimiento a `adapters/primary/tui/screen_maintenance.go` → `go test ./adapters/primary/tui -run 'TestMantenimiento|TestPaste|TestResponsive|TestScreenRender|TestNavigation'`
- [x] 3. Extraer configuración/importación a `adapters/primary/tui/screen_config.go` y optimización de duplicados a `adapters/primary/tui/screen_optimize.go`, dejando todos los archivos <650 LOC → `go test ./adapters/primary/tui -run 'TestConfig|TestOptimize|TestReindex|TestCompact|TestCompression'`
- [x] 4. Verificar regresión completa en `adapters/primary/tui`, `adapters/primary/cli`, `infrastructure` y `go vet ./...` → `go vet ./... && go test ./adapters/primary/tui ./infrastructure`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 16:43 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/tui -run 'TestScreenRegistry|TestInitialModel'` (salida 0)
      ok  	mem/adapters/primary/tui	0.511s
- 2026-12-19 16:44 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/tui -run 'TestMantenimiento|TestPaste|TestResponsive|TestScreenRender|TestNavigation'` (salida 0)
      ok  	mem/adapters/primary/tui	0.293s
- 2026-12-19 16:44 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/tui -run 'TestConfig|TestOptimize|TestReindex|TestCompact|TestCompression'` (salida 0)
      ok  	mem/adapters/primary/tui	0.335s
- 2026-12-19 16:44 -05:00 · tarea 4 · verde · vigente · `go vet ./... && go test ./adapters/primary/tui ./infrastructure` (salida 0)
      ok  	mem/adapters/primary/tui	7.815s
      ok  	mem/infrastructure	1.676s

## Siguiente
Cerrada con aprobación sobre la revisión bc3baa37c7b2.
