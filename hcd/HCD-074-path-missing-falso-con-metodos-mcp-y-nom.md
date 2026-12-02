# PATH-MISSING falso con métodos MCP y nombres de archivo sin directorio

ID: HCD-074
Tipo: fix
Carril: fast
Motivo: Al cerrar HCD-073, mem hcd analyze avisó PATH-MISSING de resources/templates/list (un método MCP) y de cmd_mcp.go (citado también con su ruta completa); ambos son falsos positivos

## Intención
Que analyze no avise PATH-MISSING de un método MCP con namespace conocido ni de un nombre de archivo sin directorio cuya ruta completa ya cita el documento

## Reproducción
Al cerrar HCD-073 (memoria 2343), `mem hcd analyze` avisó dos `PATH-MISSING` falsos: `resources/templates/list`, que es un método MCP y no una ruta, y `cmd_mcp.go`, que el documento cita sin directorio y también con su ruta completa `adapters/primary/cli/cmd_mcp.go:660-709`. `pathLike` (`domain/hcd_lens.go`) toma por ruta todo token con dos barras o una extensión conocida, y `RepoMissingPaths` solo descarta los directorios de configuración de agentes (HCD-052). Prueba: `go test ./domain -run TestHCDLens_RepoMissingPathsMetodosYNombres -count=1`.

## Alcance
Incluido: `RepoMissingPaths` (`domain/hcd_lens.go`) recibe también las rutas citadas y deja de devolver (1) una ruta ausente sin extensión cuyo primer segmento es un namespace de métodos MCP (`resources`, `tools`, `prompts`, `notifications`, `logging`, `completion`, `sampling`, `roots`, `elicitation`, `server`) y (2) un nombre de archivo sin directorio cuando el documento cita otra ruta con ese mismo nombre base. `analyzeLenses` (`domain/hcd_stage.go`) le pasa `CitedPaths(s.Doc)`. Prueba nueva en `domain/hcd_lens_test.go`.
Excluido: `CitedPaths` y `pathLike` no cambian, porque también alimentan el grafo de fichas y `TASK-NO-FILE`. Una ruta que existe en el repositorio nunca llega al filtro, así que no se oculta nada real. Un nombre sin directorio que no se cita con su ruta completa sigue avisando. HCD-073 no se edita: está cerrada y cambiar su definición invalidaría su aprobación.

## ¿Qué pasa si no lo hacemos?
Cada unidad que trata del protocolo MCP o que nombra un archivo por su nombre corto cierra con avisos falsos. Quitarlos editando el documento cambia la definición y obliga a reaprobar y a verificar todo otra vez, como pasó con HCD-050 y HCD-052.

## Alternativa más barata
No poner entre comillas invertidas los métodos MCP y citar siempre la ruta completa. Depende de que cada persona y cada agente lo recuerden, y quita el formato de código a identificadores legítimos. Filtrar en la lente cuesta unas pocas líneas puras con su prueba.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → `go test ./domain -run TestHCDLens_RepoMissingPathsMetodosYNombres -count=1` en `domain/hcd_lens_test.go`
- [x] 2. Mantener en verde las lentes y el motor HCD → `go test ./domain ./application/usecases ./adapters/primary/cli/hcd ./tests/integration -run "HCD|Lens|Analyze" -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-02 05:37 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run TestHCDLens_RepoMissingPathsMetodosYNombres -count=1` (salida 1)
      # mem/domain [mem/domain.test]
      domain/hcd_lens_test.go:18:5: too many arguments in call to RepoMissingPaths
      	have ([]string, nil)
      	want ([]string)
      domain/hcd_lens_test.go:34:35: too many arguments in call to RepoMissingPaths
      	have ([]string, []string)
      	want ([]string)
      FAIL	mem/domain [build failed]
      FAIL
- 2026-12-02 05:37 -05:00 · tarea 1 · verde · caducada · `go test ./domain -run TestHCDLens_RepoMissingPathsMetodosYNombres -count=1` (salida 0)
      ok  	mem/domain	0.183s
- 2026-12-02 05:37 -05:00 · tarea 2 · verde · caducada · `go test ./domain ./application/usecases ./adapters/primary/cli/hcd ./tests/integration -run "HCD|Lens|Analyze" -count=1` (salida 0)
      ok  	mem/domain	0.187s
      ok  	mem/application/usecases	28.837s
      ok  	mem/adapters/primary/cli/hcd	2.114s
      ok  	mem/tests/integration	9.117s
- 2026-12-02 05:38 -05:00 · tarea 1 · verde · vigente · `go test ./domain -run TestHCDLens_RepoMissingPathsMetodosYNombres -count=1` (salida 0)
      ok  	mem/domain	0.157s
- 2026-12-02 05:38 -05:00 · tarea 2 · verde · vigente · `go test ./domain ./application/usecases ./adapters/primary/cli/hcd ./tests/integration -run "HCD|Lens|Analyze" -count=1` (salida 0)
      ok  	mem/domain	0.171s
      ok  	mem/application/usecases	37.173s
      ok  	mem/adapters/primary/cli/hcd	1.861s
      ok  	mem/tests/integration	17.598s

## Siguiente
Cerrada con aprobación sobre la revisión c09793bf97b4.
