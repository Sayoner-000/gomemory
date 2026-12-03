# PATH-MISSING oculto bajo prefijos de namespaces MCP

ID: HCD-075
Tipo: fix
Carril: fast
Motivo: fix con reproducción clara y sin decisiones abiertas

## Intención
Que RepoMissingPaths descarte solo métodos MCP conocidos y siga avisando de rutas ausentes reales bajo tools/, server/, resources/, etc.

## Reproducción
Hallazgo LOW C-001 de `docs/audits/2026-12-03-acr-adm-project.md` (revisión 63b051f). `RepoMissingPaths` (`domain/hcd_lens.go:95-113`) descarta toda ruta ausente sin extensión cuyo primer segmento sea un namespace MCP (caso de la línea 107). Con datos sintéticos, rutas ausentes como tools/scripts/build, server/handlers/ o resources/static/ (directorios con barra final, que `CitedPaths` limpia) devuelven `[]` y `analyzeLenses` (`domain/hcd_stage.go:545-547`) no emite PATH-MISSING. HCD-074 justificó el filtro con «una ruta que existe nunca llega al filtro», pero el filtro actúa precisamente sobre las ausentes. Prueba: `go test ./domain -run TestHCDLens_RepoMissingPathsNoOcultaRutasReales -count=1`.

## Alcance
Incluido: en `domain/hcd_lens.go`, sustituir el filtro por prefijo `mcpMethodNamespaces` por una lista exacta `mcpMethodPaths` de los métodos MCP que `pathLike` captura (dos barras o más: `resources/templates/list` y las notificaciones `notifications/<ns>/list_changed` y `notifications/resources/updated`) y corregir el comentario de `RepoMissingPaths`. Canario nuevo en `domain/hcd_lens_test.go`.
Excluido: el descarte de nombres sin directorio cuya ruta completa cita el documento (HCD-074, parte 2) se mantiene: si la ruta completa falta, ya avisa ella. `CitedPaths` y `pathLike` no cambian porque alimentan el grafo de fichas y `TASK-NO-FILE`. HCD-074 no se edita: está cerrada.

## ¿Qué pasa si no lo hacemos?
En proyectos con directorios raíz tools/, server/ o resources/, una errata o un archivo o directorio no creado bajo ellos cierra sin aviso PATH-MISSING: la lente pierde justo la señal que existe para dar.

## Alternativa más barata
Citar siempre esas rutas con extensión o fuera de comillas invertidas. Depende de que cada persona y agente lo recuerde y no cubre directorios; la lista exacta cuesta unas líneas puras con su prueba y conserva la intención de HCD-074.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → `go test ./domain -run TestHCDLens_RepoMissingPathsNoOcultaRutasReales -count=1` en `domain/hcd_lens_test.go`
- [x] 2. Mantener en verde las lentes y el motor HCD (incluida la prueba de HCD-074) → `go test ./domain ./application/usecases ./adapters/primary/cli/hcd ./tests/integration -run "HCD|Lens|Analyze" -count=1` sobre `domain/hcd_lens.go`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-03 05:40 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run TestHCDLens_RepoMissingPathsNoOcultaRutasReales -count=1` (salida 1)
      --- FAIL: TestHCDLens_RepoMissingPathsNoOcultaRutasReales (0.00s)
          hcd_lens_test.go:51: RepoMissingPaths = ["tools/scripts/nuevo.sh"], want ["tools/scripts/build" "server/handlers" "resources/static" "tools/scripts/nuevo.sh"]
      FAIL
      FAIL	mem/domain	0.357s
      FAIL
- 2026-12-03 05:40 -05:00 · tarea 1 · verde · vigente · `go test ./domain -run TestHCDLens_RepoMissingPathsNoOcultaRutasReales -count=1` (salida 0)
      ok  	mem/domain	0.162s
- 2026-12-03 05:40 -05:00 · tarea 2 · verde · vigente · `go test ./domain ./application/usecases ./adapters/primary/cli/hcd ./tests/integration -run "HCD|Lens|Analyze" -count=1` (salida 0)
      ok  	mem/domain	0.133s
      ok  	mem/application/usecases	19.878s
      ok  	mem/adapters/primary/cli/hcd	1.485s
      ok  	mem/tests/integration	5.959s

## Siguiente
Cerrada con aprobación sobre la revisión deaf209b43db.
