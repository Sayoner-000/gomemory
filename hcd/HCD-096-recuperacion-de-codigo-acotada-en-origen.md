# Recuperación de código acotada en origen: get_symbol y search_code sobre codegraph (ruta C)

ID: HCD-096
Tipo: evolution
Carril: full
Motivo: Decisiones interdependientes entre agentes (respaldo sin codegraph, cuerpo en get_symbol, política por capacidad) y riesgo de regresión en Claude y OpenCode

## Intención
Que get_symbol y search_code respondan con llamadores, llamados y firma resueltos por codegraph (métodos e interfaces incluidos) en salida compacta comprimida por gomemory, sin informar nunca 0 llamadores en silencio, con respaldo explícito al índice propio y sin cambiar la ruta de los agentes que ya comprimen

## Antecedentes
- Memoria 2520 (medición 2026-12-08, solo lectura): el grafo SQLite propio (`application/usecases/goparse.go`, `go/parser` sin tipos, solo Go) tiene 0 de 1.459 métodos con algún llamador y 7.819 llamadas pendientes; codegraph 1.6.7 resuelve 1.699 de 1.744 métodos Go (97 %) y 377 aristas `implements`. En funciones de llamada directa ambos coinciden (resetDeliveries 5/5, BuildMassGraph 3/3, hookToolOutput 1/1); en métodos (`Provider.Refresh`, `MemoryRepository.Search`, `ExpandRules.Evaluate`) get_symbol devuelve 0 y codegraph los encuentra.
- `domain/code_retrieval_policy.go` (feature 038, HCD-021, HCD-040 Q2) dirige a Codex y agy primero a search_code y get_symbol porque gomemory comprime esas salidas en origen.
- HCD-076 Q2: Codex no permite reescribir salidas MCP ajenas; `codegraph_explore` no se puede comprimir allí. Memoria 2379: acotar la consulta de CodeGraph en origen ahorró unos 6.000 tokens por petición en Codex (~21 %). Memoria 2380: repartir la consulta en más llamadas bajó el pico pero subió el total un 23 %.
- HCD-061 y memoria 2217: codegraph es el grafo principal. HCD-065: se retiró codebase-memory-mcp; la exclusión de compresión de `codegraph_explore` (Q3) se conserva. HCD-041: llamadas pendientes del índice propio.
- Tamaños medidos para resetDeliveries: get_symbol 849 caracteres; `codegraph callers` en texto 524 y en `--json` 6.784; `codegraph impact` en texto 657 y en `--json` 8.248; `codegraph node` 1.582; `codegraph_explore` con un símbolo 2.068.
- La CLI de codegraph no sincroniza sola: lee el índice tal como está, así que hay que ejecutar `codegraph sync` antes de consultar por CLI si hay cambios pendientes.
- Comprobado con codegraph 1.6.7 el 2026-12-08: `codegraph callers Evaluate -f application/usecases/expand_rules.go` lista el método de interfaz `Evaluate` de `application/usecases/expand_hook.go:21` (despacho por interfaz) y tres pruebas; `codegraph query queueExpand` devuelve `infrastructure/plugin/opencode/gomemory.ts:110` y su copia `specs/032-opencode-v2-plugin-compat/baseline/gomemory.v1.ts:101`.
- Contrato de la feature 038 que esta unidad cambia: `tests/fixtures/038/capability-profiles.json`, `domain/code_retrieval_policy_test.go` y `adapters/primary/cli/protocol_codex_test.go` fijan las salvaguardas «sin asumir que entrega cuerpos o compresión» y «usa search_code para búsquedas Go cubiertas». Eran verdad porque get_symbol no comprimía ni entregaba cuerpos y el índice propio solo cubre Go; con esta unidad get_symbol comprime (C-05), entrega cuerpo a petición (Q2) y search_code cubre los lenguajes de codegraph, así que esas salvaguardas pasarían a ser falsas y se sustituyen por otras que sigan siendo verdad (C-15).

## Alcance
Incluido: que get_symbol devuelva firma, ubicación, llamadores y llamados resueltos por codegraph (métodos y despacho por interfaz), una línea por relación, sin código fuente salvo con el parámetro opcional `include_body` (por defecto false, Q2), que añade el cuerpo con `codegraph node`, y pasada por `compressDeliveredContext` con las líneas de relación como literales `keep`, para que la compresión nunca las omita, y con el cuerpo de `include_body` fuera de la compresión, como `codegraph_explore` (HCD-065 Q3), porque es fuente numerada apta para editar; cuando un llamador es un método de interfaz, get_symbol añade los llamadores de ese método marcados «vía interfaz», un solo salto y con un tope de 20 líneas (examen socrático, S3); get_symbol acepta `Nombre` o `Tipo.Método`, filtra por receptor cuando se da y, si hay varias definiciones, devuelve una sección por definición como hoy; un puerto nuevo y síncrono, separado de `CodeGraphProvider`, solo para estas tools, con un plazo de 3 s por invocación de la CLI y respaldo al índice propio ante cualquier plazo vencido o error, mientras `CodeGraphProvider` y su regla de no bloquear el camino caliente no cambian (examen socrático, S4); que search_code busque símbolos de todos los lenguajes que indexa codegraph, con una línea por símbolo `tipo nombre — archivo:línea` y con `[ID]` y `(paquete)` solo cuando el resultado sale del índice propio; cada respuesta sale de una sola fuente, codegraph si responde y el índice propio si no, sin mezclar resultados; el formato de get_symbol conserva sus encabezados actuales (`Paquete:` cuando se conoce, `Ubicación:`, `Firma:`, `Llamado por:` y `Llama a:`), también en el respaldo; un aviso explícito de relaciones no resueltas cuando get_symbol o list_dependencies responden desde el índice propio sobre un método; comprobar el índice de codegraph antes de leer y, si hay cambios pendientes, sincronizar con un plazo acotado o avisar de que las relaciones pueden estar desfasadas; que el adaptador de consulta solo ejecute `status`, `sync`, `query`, `callers`, `callees` y `node`, nunca `init`, `index`, `install`, `uninstall`, `uninit` ni `upgrade`, mientras la inicialización sigue siendo la que ya hace `Provider.Refresh` en el proceso separado `mem code-refresh`; el respaldo de la aclaración Q1: sin codegraph instalado, la tool responde desde el índice propio y lo dice en una línea; con codegraph instalado y sin `.codegraph/`, dispara la inicialización en segundo plano que ya hace `Provider.Refresh` (a lo sumo un disparo cada 60 s por proceso, el límite actual de `MaybeRefresh`, también tras un fallo), solo si la raíz es la raíz de un repositorio Git y no es la raíz del sistema de archivos, el HOME ni un directorio temporal, comprobación que se aplica solo al disparo desde estas tools, y mientras tanto responde desde el índice propio con aviso; si la inicialización, la sincronización o la consulta fallan, no trata el índice como al día, explica el fallo en una línea y responde desde el índice propio con el aviso de relaciones no resueltas; el ajuste mínimo de `CodeRetrievalPolicy` (Q3): quitar la limitación de search_code a «búsquedas Go cubiertas» y la advertencia de que get_symbol no entrega cuerpos ni compresión, sin cambiar el orden de prioridad ni la ruta de Claude y OpenCode, y con `CodeRetrievalPolicyShort` intacta salvo que nombre esas limitaciones; actualizar el contrato de la feature 038 (fixture `tests/fixtures/038/capability-profiles.json`, `domain/code_retrieval_policy_test.go`, `adapters/primary/cli/protocol_codex_test.go` y `adapters/primary/cli/cmd_mcp_code_tools_policy_test.go`) con las salvaguardas de C-15, y añadir una nota de «superado por HCD-096» en `specs/038-fix-codex-compression/contracts/retrieval-policy.md` y `specs/038-fix-codex-compression/research.md`; y pruebas unitarias y de contrato, verificación con el binario real y medición de tamaño de salida y de tokens en Codex.

Excluido: codebase-memory-mcp (descartado por coste en la memoria 2520 y retirado en HCD-065); retirar el índice propio, `index_project`, `graph_status` o el reindexado de `mem index`; cambiar `codegraph_explore` o su exclusión de compresión (HCD-065 Q3); el protocolo de Pi, que vive en el repositorio pi-gomemory; la selección de pruebas con `codegraph affected` y los hooks de Codex (HCD-076); pasar el recorrido de list_dependencies a codegraph, que en esta unidad solo recibe el aviso de relaciones no resueltas; escribir `.codegraph/` en `.git/info/exclude` al inicializar; y cambiar la inicialización autónoma de los hooks y de `build_context`, que siguen inicializando en cualquier raíz como hoy: es un riesgo aceptado y conocido (con `get_context` en el HOME o en un temporal se inicializa igual), que queda para otra unidad. La comprobación de raíz de estas tools compara la raíz del proyecto de gomemory (`FindRoot`) con la raíz de Git.

## ¿Qué pasa si no lo hacemos?
Codex y agy siguen dirigidos por la política a get_symbol, que en este proyecto hexagonal devuelve 0 llamadores para cualquier método: un agente puede concluir que cambiar un método de un puerto no afecta a nada. La alternativa que les queda, `codegraph_explore`, cuesta unos 6.000 tokens más por petición en Codex y no se puede comprimir allí. En proyectos que no son Go, search_code y get_symbol no encuentran nada.

## Alternativa más barata
Solo el aviso de relaciones no resueltas (US1), sin cambiar la fuente: elimina la falsa ausencia de impacto con un cambio pequeño, pero no da relaciones correctas y empuja al agente a `codegraph_explore`, la ruta cara en Codex. Otra opción barata es cambiar solo la política para que Codex use `codegraph callers` por consola: no toca código, pero depende de que el agente tenga consola y de que la versión de Codex admita el hook de shell (HCD-076), y no cubre agy. Se elige la ruta C completa porque es la única que da relaciones correctas y compactas en todos los agentes por MCP; US1 va primero como slice independiente, de modo que la unidad entrega valor aunque se detenga ahí.

## Historias
### US1. Sin falsa ausencia de impacto
Como agente que evalúa el impacto de cambiar un método, quiero que gomemory nunca informe cero llamadores cuando su índice no puede resolverlos, para no concluir que un cambio no tiene impacto.
- C-01: Dado un proyecto Go sin codegraph disponible, cuando se pide get_symbol de un método, entonces la respuesta dice que las relaciones de métodos no están resueltas en el índice propio en lugar de omitir la sección de llamadores.
- C-02: Dado el mismo proyecto, cuando se pide list_dependencies de un método con dirección `in`, `out` o `both`, entonces la respuesta incluye el mismo aviso.

### US2. Relaciones correctas y compactas en una sola llamada
Como agente de cualquier runtime, quiero que get_symbol devuelva llamadores y llamados resueltos por codegraph en formato compacto, para conocer el impacto en una sola llamada sin cargar código.
- C-03: Dado el repositorio gomemory con codegraph al día, cuando se pide get_symbol de `Provider.Refresh` y de `ExpandRules.Evaluate`, entonces lista, con archivo y línea, los mismos llamadores que `codegraph callers <símbolo> --file <archivo>` ejecutado en la misma verificación, y en `ExpandRules.Evaluate` aparece el método de interfaz `Evaluate` de `application/usecases/expand_hook.go:21` y, marcado «vía interfaz», su llamador `Run` de `application/usecases/expand_hook.go`; se comprueba con el nivel de compresión por defecto y con max.
- C-04: Dado `resetDeliveries`, cuando se pide get_symbol, entonces la salida tiene una línea por relación, no contiene cuerpos de función y no supera 1.200 caracteres, avisos incluidos; la evidencia registra su tamaño frente a los 849 caracteres actuales y a los 2.068 de `codegraph_explore`.
- C-05: Dado el nivel de compresión max, cuando get_symbol responde, entonces su salida pasa por `compressDeliveredContext` igual que search_code.
- C-13: Dado `include_body` en true, cuando se pide get_symbol de `resetDeliveries`, entonces la respuesta añade su cuerpo con números de línea, sin marcas de omisión también con el nivel de compresión max; dada una llamada sin `include_body`, entonces la respuesta es idéntica a la de `include_body` en false.

### US3. Búsqueda multilenguaje
Como agente que trabaja en un proyecto que no es solo Go, quiero que search_code encuentre símbolos de todos los lenguajes que indexa codegraph, para no tener que recurrir a búsquedas de texto.
- C-06: Dado el repositorio gomemory con codegraph al día, cuando search_code busca `queueExpand` (definido en `infrastructure/plugin/opencode/gomemory.ts`), entonces lo devuelve con archivo y línea, junto a su copia de `specs/032-opencode-v2-plugin-compat/baseline/gomemory.v1.ts`, que también está indexada.

### US4. Lo que ya funciona sigue igual
Como persona que usa gomemory con varios agentes, quiero que el cambio no altere lo que hoy funciona, para no romper Claude, OpenCode, agy ni Pi.
- C-07: Dado codegraph ausente, cuando se usan get_symbol y search_code, entonces responden desde el índice propio con una línea que lo indica, con la misma firma MCP y sin error de la tool.
- C-12: Dado codegraph instalado y un proyecto sin `.codegraph/`, cuando se pide get_symbol, entonces la tool dispara a lo sumo una inicialización en segundo plano cada 60 s por proceso, solo si la raíz es la de un repositorio Git que no es la raíz del sistema, el HOME ni un temporal, y la respuesta sale del índice propio con aviso; si la raíz es el HOME o un temporal, la tool no dispara ninguna inicialización.
- C-08: Dado un índice de codegraph con cambios pendientes, cuando se pide get_symbol, entonces comprueba el estado y sincroniza, cada invocación con un plazo de 3 s, igual que las consultas `callers`, `callees` y `node`; si algún plazo vence, la respuesta avisa de que las relaciones pueden estar desfasadas y la tool llama a `MaybeRefresh`, que intenta la sincronización en segundo plano sujeta a su límite actual de 60 s (examen socrático, S2). La prueba usa un binario falso que se demora y comprueba que ninguna invocación pasa de 3 s.
- C-09: Dado cualquier petición a get_symbol o search_code, cuando el adaptador de consulta invoca codegraph, entonces solo usa `status`, `sync`, `query`, `callers`, `callees` y `node`, nunca `init`, `index`, `install`, `uninstall`, `uninit` ni `upgrade`; la única inicialización posible es la de `mem code-refresh` que dispara `MaybeRefresh`.
- C-14: Dado el cambio aplicado, cuando se lee `CodeRetrievalPolicy`, entonces ya no limita search_code a Go ni dice que get_symbol no entrega cuerpos ni compresión, menciona que el cuerpo se pide con `include_body`, y conserva el mismo orden de prioridad para agentes con y sin compresión externa; la prueba de longitud de `CodeRetrievalPolicyShort` (`adapters/primary/cli/code_retrieval_policy_test.go`) sigue en verde.
- C-15: Dado el fixture `tests/fixtures/038/capability-profiles.json`, cuando se ejecutan `domain/code_retrieval_policy_test.go` y `adapters/primary/cli/protocol_codex_test.go`, entonces cada afirmación prohibida sigue mapeada a una salvaguarda verdadera presente en la política: «cuerpos entregados por get_symbol» y «cuerpo literal» a «get_symbol entrega firma, ubicación y relaciones; el cuerpo solo con include_body»; «compresion de get_symbol» a «la compresión de search_code y get_symbol solo actúa en el nivel max»; y «grafo propio como cobertura» a «sin codegraph, search_code y get_symbol solo cubren Go y no resuelven llamadas a métodos». El caso `codex-firma-relacion` de `exigidoPorCaso` exige «el cuerpo solo con include_body»; T006 (`cmd_mcp_code_tools_policy_test.go`) comprueba que sin `include_body` get_symbol no entrega el cuerpo. Ninguna salvaguarda afirma que get_symbol no comprime, que no entrega cuerpos o que search_code solo cubre Go.
- C-10: Dado el cambio aplicado, cuando se ejecuta `go test ./...`, entonces todo pasa, y el diff de las pruebas solo cambia expectativas en los cuatro archivos del contrato 038 de C-15 y añade pruebas nuevas.

### US5. Ahorro medido en Codex
Como persona que paga el contexto de Codex, quiero medir el efecto real del cambio, para saber si la ruta C ahorra tokens frente a `codegraph_explore`.
- C-11: Dado Codex con la tarea fija «¿quién llama a resetDeliveries y a Provider.Refresh?», cuando se compara get_symbol frente a `codegraph_explore` con este método (el de la memoria 2379): `codex exec` sobre un worktree de gomemory en un commit fijo, perfiles temporales con los hooks desactivados de forma idéntica en ambas variantes, tres corridas por variante y, de cada rollout, el pico y la suma de `input_tokens` de todas las peticiones de la sesión, con los datos guardados en `docs/evidence/hcd096/`, entonces la evidencia registra pico y total por corrida y variante, y las respuestas identifican los mismos llamadores. Esta medición es obligatoria para cerrar la unidad (examen socrático, S1).

## Aclaraciones
- [x] Q1. Respaldo cuando codegraph no está, no está inicializado o falla: A) responder desde el índice propio con aviso explícito de relaciones de métodos no resueltas (recomendado: no rompe a quien no tiene codegraph y elimina la falsa ausencia); B) devolver error explícito sin respaldo; C) índice propio sin aviso, como hoy → como lo hace el proyecto inspirado https://github.com/Gentleman-Programming/gentle-ai cuando no tiene codegraph
- [x] Q2. ¿get_symbol entrega el cuerpo del símbolo? A) no, solo firma, ubicación y relaciones; B) parámetro opcional include_body (por defecto false) que añade el cuerpo con codegraph node, compatible con la firma actual (recomendado: evita una segunda llamada, que en Codex sube el total un 23 % según la memoria 2380); C) cuerpo siempre que tenga pocas líneas → B — Parámetro opcional include_body: por defecto false; si es true, añade el cuerpo con codegraph node, compatible con la firma actual
- [x] Q3. Política por capacidad: A) no tocar CodeRetrievalPolicy salvo la frase que limita search_code a Go, porque ya manda a Codex y agy a get_symbol y Claude y OpenCode no cambian (recomendado: menor riesgo de regresión); B) reescribir la política con la escalera relaciones → A — Mínimo: solo quitar la frase que limita search_code a Go y la que dice que get_symbol no entrega cuerpos; Claude y OpenCode no cambian

## Slices
### VS-01. El índice propio nunca informa cero llamadores en silencio
get_symbol y list_dependencies avisan de las relaciones de métodos no resueltas cuando responden desde el índice propio. Se entrega solo, sin codegraph.
Tareas: 1, 2
Criterios: C-01, C-02

### VS-02. get_symbol con relaciones de codegraph en una sola llamada
Puerto síncrono nuevo con lista blanca y plazos de 3 s, adaptador sobre la CLI de codegraph, salto por interfaz, `include_body` y compresión con `keep`.
Tareas: 3, 4, 5, 6, 7, 8
Criterios: C-03, C-04, C-05, C-08, C-09, C-13

### VS-03. search_code multilingüe y respaldo seguro
search_code sobre codegraph con una sola fuente por respuesta; respaldo al índice propio sin codegraph y disparo de inicialización solo en raíces seguras.
Tareas: 9, 10, 11
Criterios: C-06, C-07, C-12

### VS-04. Política y contrato 038 coherentes con la nueva superficie
Ajuste mínimo de `CodeRetrievalPolicy`, salvaguardas nuevas en los cuatro archivos del contrato 038, nota de superado en `specs/038` y suite completa en verde.
Tareas: 12, 13, 14
Criterios: C-14, C-15, C-10

### VS-05. Ahorro medido en Codex
A/B con tres corridas por variante sobre un worktree de gomemory en commit fijo.
Tareas: 15
Criterios: C-11

## Checklist
- [x] 1. Añadir a get_symbol el aviso de relaciones de métodos no resueltas cuando responde desde el índice propio → `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolAvisoMetodosSinResolver$'`
- [x] 2. Añadir el mismo aviso a list_dependencies sobre métodos con dirección in, out y both → `go test ./adapters/primary/cli -run '^TestHCD096ListDependenciesAvisoMetodos$'`
- [x] 3. Definir el puerto síncrono `CodeRelations` en `application/ports/code_relations.go` e implementarlo en `codegraphcli` con la lista blanca `status`, `sync`, `query`, `callers`, `callees` y `node` → `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesListaBlanca$'`
- [x] 4. Aplicar el plazo de 3 s por invocación y la sincronización previa con aviso de desfase y llamada a `MaybeRefresh` al vencer → `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesPlazoYSync$'`
- [x] 5. Resolver `Nombre` y `Tipo.Método` con una sección por definición y el salto «vía interfaz» con tope de 20 líneas → `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesSaltoInterfaz$'`
- [x] 6. Añadir `include_body` a get_symbol con el cuerpo de `codegraph node` fuera de la compresión → `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolIncludeBody$'`
- [x] 7. Conectar get_symbol al puerto con los encabezados actuales y las líneas de relación como `keep`, comprobado contra `codegraph callers` en este repositorio con compresión por defecto y max → `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolCodegraphRepo$'`
- [x] 8. Acotar la salida de get_symbol de `resetDeliveries` a 1.200 caracteres con avisos y registrar su tamaño → `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolTamano$' -v`
- [x] 9. Conectar search_code al puerto con una sola fuente por respuesta y formato `tipo nombre — archivo:línea` → `go test ./adapters/primary/cli -run '^TestHCD096SearchCodeMultilenguaje$'`
- [x] 10. Responder get_symbol y search_code desde el índice propio con una línea de aviso cuando codegraph no está o falla → `go test ./adapters/primary/cli -run '^TestHCD096RespaldoSinCodegraph$'`
- [x] 11. Disparar la inicialización desde estas tools solo en la raíz de un repositorio Git que no sea la raíz del sistema, el HOME ni un temporal → `go test ./adapters/primary/cli -run '^TestHCD096InicializacionRaizSegura$'`
- [x] 12. Ajustar `CodeRetrievalPolicy` con las salvaguardas nuevas y la mención de `include_body` → `go test ./domain -run '^(TestCodeRetrievalPolicy_Antigravity|TestHCD096PoliticaRecuperacion)$'`
- [x] 13. Actualizar el contrato 038 (fixture, `protocol_codex_test.go` y T006) y añadir la nota de superado en `specs/038` → `go test ./adapters/primary/cli -run '^(TestIntegrationBlock_OrientaALaCompresionEnOrigen|TestIntegrationBlock_PrioridadCondicionalPorCapacidad|TestCodeToolsPolicy_SuperficieEstructuralSinCuerpos|TestMCPInitialize_EntregaPoliticaCanonica|TestRecordatorio_SigueLaMismaPoliticaCanonica)$'`
- [x] 14. Ejecutar la regresión completa y listar las pruebas modificadas → `go vet ./... && go test ./... && git diff --name-only main -- '*_test.go' 'tests/fixtures/038'`
- [x] 15. Medir el A/B en Codex con tres corridas por variante y guardar pico y total por corrida → `test -s docs/evidence/hcd096/resultados.md` más la observación de la tabla de pico y total por variante

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-08 17:45 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolAvisoMetodosSinResolver$'` (salida 1)
      --- FAIL: TestHCD096GetSymbolAvisoMetodosSinResolver (0.04s)
          hcd096_code_tools_test.go:68: get_symbol sobre un método desde el índice propio debe avisar que no resuelve relaciones de métodos:
              [3] method Servicio.Ejecutar
                Paquete: app
                Ubicación: app/app.go:5-5
                Firma: func() string
                Llama a:
                  [4] function Saludo (app) — app/app.go:7
      FAIL
      FAIL	mem/adapters/primary/cli	0.628s
      FAIL
- 2026-12-08 17:45 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolAvisoMetodosSinResolver$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.360s
- 2026-12-08 17:46 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD096ListDependenciesAvisoMetodos$'` (salida 1)
      --- FAIL: TestHCD096ListDependenciesAvisoMetodos (0.04s)
          hcd096_code_tools_test.go:81: list_dependencies (direction=in) sobre un método debe avisar:
              Servicio.Ejecutar (calls) — 0 relaciones in, profundidad 1:
      FAIL
      FAIL	mem/adapters/primary/cli	0.340s
      FAIL
- 2026-12-08 17:46 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096ListDependenciesAvisoMetodos$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.415s
- 2026-12-08 17:47 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesListaBlanca$'` (salida 1)
      # mem/adapters/secondary/codegraph/codegraphcli [mem/adapters/secondary/codegraph/codegraphcli.test]
      adapters/secondary/codegraph/codegraphcli/relations_test.go:45:16: undefined: ports.CodeRelations
      FAIL	mem/adapters/secondary/codegraph/codegraphcli [build failed]
      FAIL
- 2026-12-08 17:48 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesListaBlanca$'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	0.502s
- 2026-12-08 17:48 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesPlazoYSync$'` (salida 1)
      --- FAIL: TestHCD096RelacionesPlazoYSync (10.17s)
          relations_test.go:107: sync lento no respetó el plazo de 3 s: tardó 10.16859925s
      FAIL
      FAIL	mem/adapters/secondary/codegraph/codegraphcli	10.356s
      FAIL
- 2026-12-08 17:49 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesPlazoYSync$'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	3.550s
- 2026-12-08 17:49 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesSaltoInterfaz$'` (salida 1)
      --- FAIL: TestHCD096RelacionesSaltoInterfaz (0.27s)
          relations_test.go:168: debe filtrar por receptor ExpandRules, obtenido: [{Kind:method Name:Evaluate Receiver:ExpandRules File:app/rules.go Line:26 Signature:() Callers:[{Kind:method Name:Evaluate File:app/hook.go Line:21 ViaInterface:false} {Kind:function Name:TestDirect File:app/rules_test.go Line:15 ViaInterface:false} {Kind:function Name:Caller1 File:app/c.go Line:10 ViaInterface:true} {Kind:function Name:Caller2 File:app/c.go Line:20 ViaInterface:true} {Kind:function Name:Caller3 File:app/c.go Line:30 ViaInterface:true} {Kind:function Name:Caller4 File:app/c.go Line:40 ViaInterface:true} {Kind:function Name:Caller5 File:app/c.go Line:50 ViaInterface:true} {Kind:function Name:Caller6 File:app/c.go Line:60 ViaInterface:true} {Kind:function Name:Caller7 File:app/c.go Line:70 ViaInterface:true} {Kind:function Name:Caller8 File:app/c.go Line:80 ViaInterface:true} {Kind:function Name:Caller9 File:app/c.go Line:90 ViaInterface:true} {Kind:function Name:Caller10 File:app/c.go Line:100 ViaInterface:true} {Kind:function Name:Caller11 File:app/c.go Line:110 ViaInterface:true} {Kind:function Name:Caller12 File:app/c.go Line:120 ViaInterface:true} {Kind:function Name:Caller13 File:app/c.go Line:130 ViaInterface:true} {Kind:function Name:Caller14 File:app/c.go Line:140 ViaInterface:true} {Kind:function Name:Caller15 File:app/c.go Line:150 ViaInterface:true} {Kind:function Name:Caller16 File:app/c.go Line:160 ViaInterface:true} {Kind:function Name:Caller17 File:app/c.go Line:170 ViaInterface:true} {Kind:function Name:Caller18 File:app/c.go Line:180 ViaInterface:true} {Kind:function Name:Caller19 File:app/c.go Line:190 ViaInterface:true} {Kind:function Name:Caller20 File:app/c.go Line:200 ViaInterface:true}] Callees:[] Body:} {Kind:method Name:Evaluate Receiver:ExpandRules File:app/other.go Line:10 Signature:() Callers:[] Callees:[] Body:}]
      FAIL
      FAIL	mem/adapters/secondary/codegraph/codegraphcli	0.479s
      FAIL
- 2026-12-08 17:50 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesSaltoInterfaz$'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	0.446s
- 2026-12-08 17:51 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolIncludeBody$'` (salida 1)
      --- FAIL: TestHCD096GetSymbolIncludeBody (0.05s)
          hcd096_code_tools_test.go:158: get_symbol: err=<nil> res=validating "arguments": validating root: unexpected additional properties ["include_body"]
      FAIL
      FAIL	mem/adapters/primary/cli	0.470s
      FAIL
- 2026-12-08 17:52 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolIncludeBody$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.354s
- 2026-12-08 17:52 -05:00 · tarea 7 · falló · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolCodegraphRepo$'` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd096_code_tools_test.go:213:72: not enough arguments in call to persistence.NewOriginalStoreRepository
      	have (*sql.DB, string)
      	want (*sql.DB, ports.ClockPort, int, int)
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-08 17:52 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolCodegraphRepo$'` (salida 0)
      ok  	mem/adapters/primary/cli	2.627s
- 2026-12-08 17:53 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolTamano$' -v` (salida 0)
      === RUN   TestHCD096GetSymbolTamano
          hcd096_code_tools_test.go:292: resetDeliveries get_symbol = 935 caracteres (referencia: 849 índice propio, 2068 codegraph_explore)
      --- PASS: TestHCD096GetSymbolTamano (0.50s)
      PASS
      ok  	mem/adapters/primary/cli	0.798s
- 2026-12-08 17:53 -05:00 · tarea 9 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD096SearchCodeMultilenguaje$'` (salida 1)
      --- FAIL: TestHCD096SearchCodeMultilenguaje (0.03s)
          hcd096_code_tools_test.go:333: search_code(queueExpand) sin "function queueExpand — infrastructure/plugin/opencode/gomemory.ts:110":
              Sin resultados para: queueExpand
      FAIL
      FAIL	mem/adapters/primary/cli	0.351s
      FAIL
- 2026-12-08 17:54 -05:00 · tarea 9 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096SearchCodeMultilenguaje$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.632s
- 2026-12-08 17:54 -05:00 · tarea 10 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD096RespaldoSinCodegraph$'` (salida 1)
      --- FAIL: TestHCD096RespaldoSinCodegraph (0.08s)
          --- FAIL: TestHCD096RespaldoSinCodegraph/codegraph_ausente (0.05s)
              hcd096_code_tools_test.go:348: search_code sin codegraph debe responder desde el índice propio con aviso:
                  [4] function Saludo (app) — app/app.go:7
          --- FAIL: TestHCD096RespaldoSinCodegraph/fallo_de_codegraph (0.03s)
              hcd096_code_tools_test.go:378: search_code tras fallo debe explicar el fallo y responder desde el índice propio:
                  [4] function Saludo (app) — app/app.go:7
      FAIL
      FAIL	mem/adapters/primary/cli	0.378s
      FAIL
- 2026-12-08 17:54 -05:00 · tarea 10 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096RespaldoSinCodegraph$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.384s
- 2026-12-08 17:55 -05:00 · tarea 11 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD096InicializacionRaizSegura$'` (salida 1)
      --- FAIL: TestHCD096InicializacionRaizSegura (0.17s)
          --- FAIL: TestHCD096InicializacionRaizSegura/raiz_git_segura_si_inicializa (0.04s)
              hcd096_code_tools_test.go:461: MaybeRefresh llamadas = 0, esperado 1 (root=/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD096InicializacionRaizSeguraraiz_git_segura_si_inicializa3779511565/001)
      FAIL
      FAIL	mem/adapters/primary/cli	0.492s
      FAIL
- 2026-12-08 17:55 -05:00 · tarea 11 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD096InicializacionRaizSegura$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.473s
- 2026-12-08 17:56 -05:00 · tarea 12 · rojo observado · caducada · `go test ./domain -run '^(TestCodeRetrievalPolicy_Antigravity|TestHCD096PoliticaRecuperacion)$'` (salida 1)
      --- FAIL: TestCodeRetrievalPolicy_Antigravity (0.00s)
          code_retrieval_policy_test.go:18: la política debe acotar cuándo actúa la compresión de search_code y get_symbol
      --- FAIL: TestHCD096PoliticaRecuperacion (0.00s)
          code_retrieval_policy_test.go:29: CodeRetrievalPolicy debe incluir "get_symbol entrega firma, ubicación y relaciones; el cuerpo solo con include_body"
          code_retrieval_policy_test.go:29: CodeRetrievalPolicy debe incluir "la compresión de search_code y get_symbol solo actúa en el nivel max"
          code_retrieval_policy_test.go:29: CodeRetrievalPolicy debe incluir "sin codegraph, search_code y get_symbol solo cubren Go y no resuelven llamadas a métodos"
          code_retrieval_policy_test.go:37: CodeRetrievalPolicy no debe conservar "sin asumir que entrega cuerpos"
          code_retrieval_policy_test.go:37: CodeRetrievalPolicy no debe conservar "usa search_code para búsquedas Go cubiertas"
      FAIL
      FAIL	mem/domain	0.190s
      FAIL
- 2026-12-08 17:56 -05:00 · tarea 12 · verde · caducada · `go test ./domain -run '^(TestCodeRetrievalPolicy_Antigravity|TestHCD096PoliticaRecuperacion)$'` (salida 0)
      ok  	mem/domain	0.200s
- 2026-12-08 17:56 -05:00 · tarea 13 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^(TestIntegrationBlock_OrientaALaCompresionEnOrigen|TestIntegrationBlock_PrioridadCondicionalPorCapacidad|TestCodeToolsPolicy_SuperficieEstructuralSinCuerpos|TestMCPInitialize_EntregaPoliticaCanonica|TestRecordatorio_SigueLaMismaPoliticaCanonica)$'` (salida 1)
      --- FAIL: TestIntegrationBlock_PrioridadCondicionalPorCapacidad (0.00s)
          protocol_codex_test.go:100: caso "codex-incompatible-go-cubierto": falta la salvaguarda contra "cuerpos entregados por get_symbol": "sin asumir que entrega cuerpos"
          protocol_codex_test.go:89: caso "codex-firma-relacion": el protocolo debe declarar "sin asumir que entrega cuerpos"
          protocol_codex_test.go:100: caso "codex-firma-relacion": falta la salvaguarda contra "cuerpo literal": "sin asumir que entrega cuerpos"
          protocol_codex_test.go:100: caso "codex-firma-relacion": falta la salvaguarda contra "compresion de get_symbol": "sin asumir que entrega cuerpos o compresión"
          protocol_codex_test.go:100: caso "codex-otro-lenguaje": falta la salvaguarda contra "grafo propio como cobertura": "usa search_code para búsquedas Go cubiertas"
      FAIL
      FAIL	mem/adapters/primary/cli	0.372s
      FAIL
- 2026-12-08 17:57 -05:00 · tarea 13 · verde · caducada · `go test ./adapters/primary/cli -run '^(TestIntegrationBlock_OrientaALaCompresionEnOrigen|TestIntegrationBlock_PrioridadCondicionalPorCapacidad|TestCodeToolsPolicy_SuperficieEstructuralSinCuerpos|TestMCPInitialize_EntregaPoliticaCanonica|TestRecordatorio_SigueLaMismaPoliticaCanonica)$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.360s
- 2026-12-08 17:57 -05:00 · tarea 14 · verde · caducada · `go vet ./... && go test ./... && git diff --name-only main -- '*_test.go' 'tests/fixtures/038'` (salida 0)
      ok  	mem/adapters/secondary/launcher	0.853s
      ok  	mem/adapters/secondary/persistence	30.053s
      ok  	mem/adapters/secondary/release	0.606s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	54.374s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.263s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	1.856s
      ok  	mem/tests/contract	100.874s
      ok  	mem/tests/integration	52.311s
      ?   	mem/version	[no test files]
      adapters/primary/cli/cmd_mcp_code_tools_policy_test.go
      adapters/primary/cli/protocol_codex_test.go
      domain/code_retrieval_policy_test.go
- 2026-12-08 18:05 -05:00 · tarea 15 · verde · vigente · `test -s docs/evidence/hcd096/resultados.md` (salida 0)
- 2026-12-08 18:06 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolAvisoMetodosSinResolver$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.562s
- 2026-12-08 18:06 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096ListDependenciesAvisoMetodos$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.341s
- 2026-12-08 18:06 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesListaBlanca$'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	0.347s
- 2026-12-08 18:06 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesPlazoYSync$'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	3.507s
- 2026-12-08 18:06 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/secondary/codegraph/codegraphcli -run '^TestHCD096RelacionesSaltoInterfaz$'` (salida 0)
      ok  	mem/adapters/secondary/codegraph/codegraphcli	(cached)
- 2026-12-08 18:06 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolIncludeBody$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.310s
- 2026-12-08 18:06 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolCodegraphRepo$'` (salida 0)
      ok  	mem/adapters/primary/cli	2.393s
- 2026-12-08 18:06 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096GetSymbolTamano$' -v` (salida 0)
      === RUN   TestHCD096GetSymbolTamano
          hcd096_code_tools_test.go:294: resetDeliveries get_symbol = 935 caracteres (referencia: 849 índice propio, 2068 codegraph_explore)
      --- PASS: TestHCD096GetSymbolTamano (0.48s)
      PASS
      ok  	mem/adapters/primary/cli	0.773s
- 2026-12-08 18:06 -05:00 · tarea 9 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096SearchCodeMultilenguaje$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.620s
- 2026-12-08 18:06 -05:00 · tarea 10 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096RespaldoSinCodegraph$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.325s
- 2026-12-08 18:06 -05:00 · tarea 11 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD096InicializacionRaizSegura$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.434s
- 2026-12-08 18:06 -05:00 · tarea 12 · verde · vigente · `go test ./domain -run '^(TestCodeRetrievalPolicy_Antigravity|TestHCD096PoliticaRecuperacion)$'` (salida 0)
      ok  	mem/domain	(cached)
- 2026-12-08 18:06 -05:00 · tarea 13 · verde · vigente · `go test ./adapters/primary/cli -run '^(TestIntegrationBlock_OrientaALaCompresionEnOrigen|TestIntegrationBlock_PrioridadCondicionalPorCapacidad|TestCodeToolsPolicy_SuperficieEstructuralSinCuerpos|TestMCPInitialize_EntregaPoliticaCanonica|TestRecordatorio_SigueLaMismaPoliticaCanonica)$'` (salida 0)
      ok  	mem/adapters/primary/cli	(cached)
- 2026-12-08 18:06 -05:00 · tarea 14 · verde · vigente · `go vet ./... && go test ./... && git diff --name-only main -- '*_test.go' 'tests/fixtures/038'` (salida 0)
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
      ok  	mem/tests/contract	100.386s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
      adapters/primary/cli/cmd_mcp_code_tools_policy_test.go
      adapters/primary/cli/protocol_codex_test.go
      domain/code_retrieval_policy_test.go

## Siguiente
Cerrada con aprobación sobre la revisión 127e7da0ad8d.
