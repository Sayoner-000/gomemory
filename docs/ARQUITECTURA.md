# Arquitectura de gomemory

Este documento resume, por versión y por unidad HCD, las piezas de código que sostienen cada cambio. La descripción de capas, adaptadores, flujos de instalación y contratos de agentes está en [architecture.md](architecture.md); se conserva esa ruta porque la enlazan otras guías del repositorio.

La [guía técnica](Guia-Tecnica_GOMEMORY-v2.78.html) resume la arquitectura completa en una sola página (HTML imprimible a PDF), la [guía SDD_HCD](Guia-SDD_HCD_GOMEMORY-v2.78.html) explica cómo usar gomemory en un harness con Spec Kit y con HCD, y el [manual de referencia para desarrolladores](Manual-Referencia-Developers-GOMEMORY.html) junto con la [guía de explicación](Guia-Explicacion-Developers-GOMEMORY.html) detallan la convivencia del grafo Go propio con CodeGraph y los protocolos operativos. El repositorio conserva solo la edición vigente de cada guía. Las secciones de versión de este documento van de la más reciente a la más antigua a partir de la v2.63.0; las anteriores conservan el orden en que se escribieron.

## Revisión externa opcional tras la fusión (v2.78.0)

HCD-133 añade el paso 4 a la plantilla `infrastructure/templates/hcd/hcd-fusion/SKILL.md`: una pregunta con «No» por defecto que ofrece `defensive-qa-audit` (ADM) o `adversarial-consensus-review` (ACR). Solo cambia la skill. La línea `Revisión externa:` del informe es informativa y `ParseFusion` la ignora, como comprueba `tests/contract/hcd133_external_review_test.go`.

## Puerta de fusión en el motor y aviso de compactación en agy (v2.77.0)

HCD-131 lleva la puerta de `/hcd-fusion` al dominio. `domain/hcd_doc.go` lee la sección `## Fusión` sin incluirla en las revisiones de la definición ni del trabajo, y `domain/hcd_stage.go` calcula `FusionSatisfied`: la `work_revision` citada debe ser la vigente y `Resultado:` no puede estar vacío; en la ceremonia completa no vale la omisión. `ParseFusion` trata como omisión «omitida» seguida de cualquier separador, no solo de `:` (HCD-132). `NextAction` apunta a `hcd-fusion` cuando todas las tareas tienen verde y falta la fusión, y `Analyze` añade `FUSION-MISSING` o `FUSION-INVALID` como `CRITICAL`, lo que bloquea `Close`. Los nueve `Stage` y `ProtocolVersion 2` no cambian.

HCD-130 mueve `hc.readStdin()` al principio de `hookTurnEnd` (`adapters/primary/cli/hook_session.go`): adopta el `session_id` del payload antes de `computeCompactNudge`, así que `perConversationPath` lee la huella de la conversación correcta aunque el host no haya enlazado su proceso. HCD-129 declara `CompactionAgentTurnChannel` en la entrada `agy` de `domain.KnownAgents`, con la evidencia en `docs/evidence/hcd129/`.

## Confianza de los hooks de Codex (v2.76.2)

En HCD-124 y HCD-125, `CheckCodexHookTrust` consulta `hooks/list` del servidor de Codex para comprobar la autorización de cada acción. El diagnóstico conserva los detalles del registro y no propone reinstalar hooks pendientes de autorización. Desde HCD-126, `setupCodexGlobal` y el diagnóstico resuelven el perfil con `CodexConfigPath`.

## Evidencia de dependencias (v2.76.1)

HCD-123 centraliza la evidencia en `hcd-playbook.md`. Las skills remiten a HCD-DEPS-01 y `domain/seed.go` conserva la huella anterior para actualizar las plantillas sin sobrescribir personalizaciones.

## Constitución sin fechas y vigencia de librerías (v2.76.0)

HCD-121 y HCD-122 solo cambian plantillas, huellas y pruebas contractuales. La plantilla de constitución (`speckit-constitution-gen.md`) sube a 2.4.0: ya no fija la fecha de corte ni la última enmienda, y la Política Context7 de la §0 añade la «Validación abierta», con Context7 anónimo y los comandos públicos de cada registro. El Playbook (`hcd-playbook.md`) añade HCD-DEPS-01 y su fila §0 en Engineering Guardrails, y las skills `hcd-define` y `hcd-fusion` la citan. `domain/seed.go` mueve las huellas vigentes de la constitución y del Playbook a `PreviousDefaultSHA256`, así que `mem update` actualiza solas las copias sin editar. `tests/contract/hcd122_deps_test.go` (`TestHCDDeps`) protege el contrato. El motor no impone la regla: no hay una puerta sobre los manifiestos sin la evidencia de un piloto.

## Paso `/hcd-fusion` y diseño mantenible (v2.75.0)

HCD-120 solo cambia plantillas y la instalación. La skill nueva `infrastructure/templates/hcd/hcd-fusion/SKILL.md` (y su comando de OpenCode en `infrastructure/templates/hcd/commands/hcd-fusion.md`) se registra en `HCDSkillNames` (`adapters/primary/setup/hcd_skills_setup.go`), de modo que la instalación y la desinstalación la tratan como al resto de skills HCD. La plantilla de constitución (`speckit-constitution-gen.md`) sube a 2.3.0 con la §16.1 y el Playbook (`hcd-playbook.md`) añade HCD-QUALITY-01 a 07. `domain/seed.go` registra las huellas nuevas y conserva las anteriores en `PreviousDefaultSHA256` para actualizar las copias sin modificar. El motor no impone el paso: es una regla de las skills hasta que un piloto justifique una puerta en `mem hcd`.

## Selección de rama antes de editar (v2.74.0)

La skill de entrada de HCD comprueba la rama, la base y los cambios locales antes de iniciar o retomar el trabajo. El hook y las plantillas de planificación y MCP remiten a esa comprobación. El motor conserva la política de avisos de HCD-107.

## Simplificación de HCD y de `gitlab-release` (v2.73.2)

HCD-110 solo cambia las plantillas de skills (`infrastructure/templates/hcd/*/SKILL.md` y `infrastructure/templates/gitlab-release/SKILL.md`) y su documentación. El motor `mem hcd` y sus requisitos de evidencia y aprobación no cambian: la skill de entrada `hcd` reúne las reglas comunes, cada paso reutiliza la última respuesta del motor mientras siga vigente y la vía rápida agrupa el trabajo en tres bloques.

## Consultas de CodeGraph de solo lectura y salida acotada en `verify` (v2.73.1)

**Solo lectura (HCD-109, H-01).** `allowedQuerySubcommands` (`adapters/secondary/codegraph/codegraphcli/relations.go`) es la lista blanca de subcomandos que el adaptador de consulta puede lanzar: `status`, `query`, `callers`, `callees`, `node`, `affected`, `impact` y `cycles`. No incluye `sync`, `init`, `index` ni otros que escriben. `ensureRelationsReady` lee `status --json` y, si hay cambios pendientes, devuelve `stale=true` con un aviso en vez de sincronizar el índice. Lo usan `SearchSymbols`, `SymbolDetails`, `AffectedTests`, `SymbolImpact` y `Cycles`.

**Salida acotada (HCD-109, H-02).** `Workspace.Run` (`adapters/secondary/hcdfiles/workspace.go`) escribe `stdout` y `stderr` en un `boundedRunBuffer` con tope `maxRunOutput` (8 MiB). Al superarlo, el buffer descarta el exceso, cancela el contexto (y con él el árbol de procesos) y `Run` devuelve un error en lugar de un extracto. Si no se supera, el extracto pasa por `domain.ProtectText` antes de recortarse.

## Política Git, traspaso de planes, Splash e impacto en HCD (v2.73.0)

**Política Git (HCD-107).** `domain.HCDGitFlow` (`domain/hcd_branch.go`) tiene tres valores: `off` (por defecto), `batch` y `per-unit`. `HCD.ConfigureGitFlow` lo recibe desde `hcd_git_flow` en `settings.json`, y `mem settings --hcd-git-flow` lo valida con `applyHCDGitFlow`. Con `off`, HCD no emite avisos de rama ni propone comandos git; `HCDGitInfo` publica el estado del árbol como dato pasivo en `data.git`. Los avisos de rama protegida de la v2.67.0 solo se emiten con `per-unit`.

**Traspaso de planes (HCD-107).** `mem hcd start --from-plan <archivo|->` lee un plan atómico aprobado (árbol Markdown o JSON) con `domain.ParseAtomicPlan` y genera el documento de la unidad con `domain.RenderUnitFromPlan`, sin volver a descomponer las tareas.

**Splash (HCD-107).** El caso de uso admite una sola ronda completa de Splash por unidad. Las revalidaciones con `mem hcd review --kind splash --recheck` solo comprueban los hallazgos abiertos de la ronda anterior.

**Impacto (HCD-108).** El puerto `ports.CodeImpactAnalyzer` (`application/ports/code_impact.go`) define `AffectedTests`, `SymbolImpact` y `Cycles`. `CompositeImpactAnalyzer` (`application/usecases/hcd_impact_fallback.go`) consulta primero el proveedor de CodeGraph y, si falla o no está configurado, `GoGraphImpactAnalyzer`, que responde desde el grafo Go propio con `source: go-graph` y sin detección de ciclos. `HCD.Impact` (`application/usecases/hcd_impact.go`) tiene un presupuesto de 4 s; sin archivos ni símbolo, toma los archivos cambiados con `HCDChangedFilesReader`. `mem hcd analyze` adjunta el resultado en `data.impact` sin bloquear y añade el hallazgo informativo `IMPORT-CYCLES` si hay ciclos de importación.

## Avisos de nuevas versiones y verificación del binario publicado (v2.72.0)

**Avisos (HCD-105).** `domain.UpdateNotice` (`domain/update_check.go`) describe una versión estable nueva, y `usecases.UpdateNoticeInput` y `UpdateNoticeDecision` (`application/usecases/lifecycle_notice.go`) deciden si se muestra. Los comandos interactivos de `mem` y `get_context` leen la caché que escribe el hook de arranque, sin esperar a la red y sin alterar las salidas JSON o NDJSON.

**Verificación (HCD-102).** `scripts/verify-release-version.sh` descarga los archivos de un tag explícito, comprueba su SHA-256 y la versión que declara el binario en macOS arm64 y Linux amd64/arm64, sin instalarlo.

## Verificación HCD con una sola huella (v2.56.0)

Los comandos HCD que modifican una unidad calculan la huella del código una vez en lugar de dos, y `mem hcd` acepta `--client pi`. [Verificación HCD y sus límites](HCD-VERIFICATION.md).

## Lectura del historial y duplicados (v2.55.2)

`ContextMemorySummaryLister` es un puerto opcional: entrega ID, tipo, sesión, título visible y ruta sin los cuerpos del historial. `Builder` conserva la ventana reciente y degrada a `ListAll` si la proyección falla. La detección de duplicados usa candidatos de un índice invertido y mantiene Jaccard exacto. Véase [rendimiento y compromisos de memoria](PERFORMANCE.md).

## Expand (040)

`hook expand` adapta el payload del harness a `ExpandSignals`, consulta una vez el router puro `domain.RouteSupertools` y ejecuta sus acciones mediante `usecases.ExpandHook`. Las reglas se evalúan primero; después se agrega contexto y se ejecutan las observaciones silenciosas. El adaptador aplica los interruptores, deduplica sugerencias por episodio y renderiza el dialecto del harness sin aprobar herramientas.

Los puertos `RuleSourcePort` y `AgentConfigReaderPort` aíslan la lectura de reglas y configuración. `ObservationQueueRepository` y `ShieldStateRepository` conservan el estado de archivos; `InstinctRepository` y `InstinctGlobalRepository` aíslan las estadísticas y la promoción entre proyectos. El composition root construye todos los adaptadores.

La ruta ligera del hook no abre SQLite para permitir herramientas ni observar comandos. Solo abre el contenedor completo al registrar una activación o plegar observaciones. Las decisiones tienen presupuesto de 150 ms y fallo abierto; el registro se realiza después de emitir la decisión, con su propio límite. La inyección de instincts ocurre únicamente en `Builder`, con umbral 0,7 e interruptores aplicados.

Consulta [expand.md](expand.md) para comandos, formatos, permisos, límites y excepciones de cada harness.

## HCD (045)

HCD conduce una unidad de trabajo por su ceremonia: `define → clarify → approve → slice → tasks → implement → verify → close` en el carril completo, o la Vía rápida (`define → tasks → implement → verify → close`, sin `approve` ni `slice`). La persona la recorre con las skills `/hcd` o `$hcd` y `hcd-*`; cada skill llama al motor `mem hcd`, que es el único que registra aclaraciones, aprobaciones, evidencia y cierres.

- **Dominio** (`domain/hcd.go`, `hcd_doc.go`, `hcd_stage.go`): `ParseUnitDoc` lee el documento de la unidad; `domain.HCDState` deriva el paso, la siguiente skill, el gate de evidencia, el gate TDD (`RedMissing`) y `Analyze`. El paso nunca se guarda.
- **Revisiones**: la de la definición (todas sus secciones obligatorias: Intención, Reproducción, Alcance, «¿Qué pasa si no lo hacemos?», «Alternativa más barata», Historias y Aclaraciones) es la que aprueba `approve`; la de trabajo (la definición más Slices y Checklist, sin casillas) es la que usan la evidencia y el cierre.
- **Caso de uso** (`application/usecases/hcd.go`): `Start`, `Show`, `Clarify`, `Approve`, `Verify`, `Analyze`, `Close`, `Cancel`, `Promote`, `Rename` y `ActiveHCDContext`. Las decisiones se reflejan como memorias `decision`.
- **Puertos** (`application/ports/hcd.go`): `HCDStore` (unidades, evidencia y aprobaciones), `HCDWorkspace` (documento, huella y ejecución) y `HCDContextRepository` (sección «HCD activo» del contexto de arranque).
- **Adaptadores**: `persistence.HCDStore` sobre las tablas `hcd_units`, `hcd_evidence`, `hcd_approvals`, `hcd_definition_reviews` y `hcd_pending_retargets` (ADR 0003); `hcdfiles.Workspace`, que solo escribe bajo `hcd/` sin seguir symlinks, mueve documentos con semántica atómica no-replace por plataforma, calcula la huella (`HEAD` más los archivos cambiados y sin rastrear, excluyendo `hcd/`) y ejecuta las comprobaciones con tiempo límite; `cli/hcd`, el motor con salida `--json`; y el formulario «Especificación» de la TUI.
- **Normas transversales**: el caso de uso resuelve la Constitución y el Playbook vigentes (`ConfigureNorms`, sobre `ResolvePinnedDoc`). Cada aprobación guarda sus huellas; si cambian tras aprobar la definición, `HCDState.NormsChanged` hace que `analyze` lo reporte y que el cierre exija reaprobar.
- **Hook**: en Claude Code, `mem hook expand pre-tool` avisa una vez por sesión, sin bloquear, al editar código sin unidad activa. Solo consulta la tabla de unidades, para caber en el plazo del hook.

La única fuente de contenido es el documento `hcd/HCD-NNN-<slug>.md`, que viaja en el PR. SQLite guarda solo el control: qué unidad está activa, qué se observó y qué aprobó la persona.

## Optimización de grafos y relaciones (HCD-025)

El subsistema de optimización sanea el grafo de relaciones entre memorias, las estructuras del grafo de código interno en SQLite y los residuos de snapshots de proveedores externos:

- **Dominio** (`domain/optimize.go`): modelos de reporte `StorageOptimizationReport` (relaciones huérfanas, duplicadas consolidadas, nodos/aristas/paquetes de código saneados y optimizaciones PRAGMA/FTS), `ExternalProviderOptimizeReport` y `OptimizeReport` general.
- **Puertos**: `MaintenanceRepository.OptimizeStorage` en `application/ports/maintenance_repository.go` y `CodeGraphMaintainer` en `application/ports/code_graph_maintainer.go`.
- **Caso de uso** (`application/usecases/optimize_graph.go`): `OptimizeGraph` valida el ámbito (`all`, `internal`, `external`), rechaza combinaciones de flags contradictorias y llama, cada uno por su puerto, al repositorio de mantenimiento y a los proveedores de código registrados.
- **Persistencia** (`adapters/secondary/persistence/optimize_storage.go`): sanea SQLite en una transacción limitada al proyecto, borra en orden (nodos, aristas y paquetes huérfanos), purga de filas huérfanas en el índice virtual FTS5 `code_search` antes del `optimize`, y ejecución de `PRAGMA optimize`.
- **Proveedor externo** (`adapters/secondary/codegraph/codegraphcli`): sanea snapshots huérfanos o corruptos en `.memory/`, maneja la ausencia del binario `codegraph` en PATH de forma no bloqueante y permite reindexado explícito con `--reindex-external`.
- **Interfaces primarias**: comando `mem optimize` (`adapters/primary/cli/cmd_optimize.go`) con soporte para `--dry-run`, `--yes`, `--target` y `--reindex-external`, y opción 4 en el menú de mantenimiento interactivo de la TUI (`adapters/primary/tui/tui.go`).

## Hooks de subagentes, regla `graph-before-grep` y contexto de edición (HCD-026 a HCD-029)

Este bloque extiende el ciclo de vida de los hooks de gomemory en los cuatro runtimes soportados (Claude Code, OpenAI Codex, Antigravity y OpenCode):

- **Aviso mínimo a subagentes (HCD-026)**:
  - CLI `mem hook subagent-start` y adaptadores dialectales (`hook_agy.go`, plugin OpenCode).
  - Al crearse un subagente o proceso delegado, el harness inyecta solo un recordatorio breve de solo lectura en vez de todas las memorias del proyecto, para no gastar el presupuesto de tokens del contexto hijo.

- **Regla del core `graph-before-grep` (HCD-027)**:
  - Dominio (`domain/rules_graph.go`): define la detección de comandos `grep` o `git grep` dirigidos a código fuente cuando un índice de grafo cubre la ruta buscada (desde la 2.54, también fuera del proyecto de la sesión; ver la sección de la 2.54).
  - Adaptador `hook expand pre-tool`: bloquea la ejecución de búsquedas por texto plano sobre código indexado e instruye al agente a consultar el grafo (`codegraph_explore`, `search_code`, `get_symbol`). No interfiere en búsquedas sobre documentación ni archivos fuera del grafo.

- **Contexto de grafo en edición de código (HCD-028)**:
  - Puertos (`application/ports/edit_context_source.go`): abstracción para consultar dependencias y llamadores del símbolo afectado.
  - Casos de uso (`application/usecases/edit_context.go`): genera el contexto acotado por presupuesto de tokens.
  - Persistencia (`adapters/secondary/persistence/edit_context.go`): registra la huella de archivo y sesión para inyectar la información una sola vez por archivo editado.
  - Integración en runtimes: se ejecuta en los hooks pre-tool de edición (`edit`, `Edit`, `write_file`) en Claude, Codex, Agy y OpenCode.

- **Persistencia y saneamiento incremental del grafo interno (HCD-029)**:
  - `adapters/secondary/persistence/code_graph.go` (`ReplaceFileNodes`): al reindexar un archivo por cambios de hash, captura previamente las aristas entrantes provenientes de otros archivos.
  - Tras sustituir los nodos del archivo, restaura las aristas entrantes asociándolas a los nuevos identificadores de nodo por identidad del símbolo. Si un símbolo fue eliminado, su arista se descarta en lugar de apuntar a un nodo incorrecto o quedar huérfana en SQLite.

## Regla `native-edit-over-scripts` y numeración de unidades HCD (HCD-030 y HCD-031)

- **Regla del core `native-edit-over-scripts` (HCD-030)**:
  - Dominio (`domain/rules_edit.go`): define la detección de scripts inline (`python`, `python3`, `node`, `bun`, `deno`, `ruby`, `perl`), herramientas de reemplazo in-place (`sed -i`, `awk`) y redirecciones de terminal (`cat >`, `echo >`, `printf >`, `tee`) dirigidos a sobrescribir archivos de código con extensiones comunes (`.ts`, `.tsx`, `.js`, `.jsx`, `.vue`, `.svelte`, `.astro`, `.go`, `.py`, `.rs`, `.java`, `.kt`, `.cs`, `.cpp`, `.php`, `.rb`, `.swift`, `.sh`, `.dart`, `.sql`, etc.).
  - Adaptador `hook expand pre-tool`: bloquea el comando en los cuatro runtimes e instruye al agente a usar las herramientas de edición nativas (`edit_file`/`Edit`) para preservar diffs limpios y activar la inyección de contexto de grafo (`HCD-028`).

- **Correlatividad y numeración de unidades desde disco (HCD-031)**:
  - Puertos (`application/ports/hcd.go`): método `MaxUnitNumber()` en `HCDWorkspace`.
  - Adaptadores (`adapters/secondary/hcdfiles/workspace.go`): escanea `hcd/HCD-*.md` para extraer el prefijo numérico más alto en disco.
  - Casos de uso (`application/usecases/hcd.go`): `HCD.Start` calcula `MAX(sqlite_max, disk_max) + 1`. En un clon nuevo con la base SQLite recién creada, la numeración continúa desde la unidad más alta del disco en vez de volver a `HCD-001`.

## Herramientas nativas en todo proyecto, esquemas MCP y reglas de trabajo v3 (2.54)

**Lectura nativa.** `domain/rules_read.go` añade la regla de serie `native-read-over-shell`. Detecta la lectura de un archivo de código con lectores de consola (`cat`, `sed`, `head`, `awk`…) y con intérpretes inline que reciben la ruta como argumento. El veredicto depende del runtime: `RuleInput.Agent`, que el adaptador deriva del dialecto del hook con `agentOfDialect`, bloquea en Claude Code y OpenCode y solo avisa en Codex, que no tiene lectura nativa.

**Cobertura del grafo por ruta.** `RuleInput.GraphCoverage(path)` devuelve las extensiones que indexa el grafo que cubre una ruta concreta. La implementa el adaptador (`newGraphCoverage` en `adapters/primary/cli/hook_expand_graph.go`), que es quien puede mirar el disco: dentro de la raíz usa el grafo del proyecto, fuera sube hasta el `.codegraph/` más cercano y, para un directorio, exige que contenga código indexado con un recorrido acotado a 4.000 entradas. El dominio resuelve antes `cd` y `git -C`, y solo aplica las extensiones del proyecto de la sesión a rutas relativas a él.

**Esquemas MCP.** `clikit.AddTool` publica todo objeto con `properties` y los campos `any` como `object`. Sin eso, algunos clientes rechazaban la lista de tools entera y el agente se quedaba sin las tools de gomemory.

**Reglas de trabajo v3.** La semilla `infrastructure/templates/agent-preamble.md` agrupa las reglas en cuatro bloques e incluye un glosario de siglas (ACR, ADM, HCD). Su huella vigente está en `domain/seed.go`; la de la v2 queda en `PreviousDefaultSHA256`, así que `UpgradePristineSeeds` actualiza las semillas que nadie editó. El recordatorio de arranque (`locales/*/get_context.md.tmpl`) y el protocolo del plugin de OpenCode repiten la regla de herramientas nativas.

## Revisión de seguimiento, avisos de analyze y una sesión por agente (HCD-032 a HCD-036)

**Revisión ACR de seguimiento (HCD-032 y HCD-035).** `StartReviewSince`
(`application/usecases/start_review.go`) enlaza una revisión con otra anterior
ya terminada. El dominio decide qué se hereda (`domain/review_inheritance.go`)
y `adapters/secondary/gitdiff` calcula con git el delta entre los dos commits.
Para estimar el ahorro, el port `RevisionFiles` lee el alcance tal como estaba
en el commit con un solo `git cat-file --batch`, y
`usecases.ReviewSinceSavings` lo cuenta con el `TokenCounter` de siempre. El
cálculo en sí es una función pura (`domain/review_savings.go`).

**Avisos de `analyze` (HCD-034).** `domain/hcd_lens.go` detecta tareas sin
archivo, rutas citadas y alternativas de relleno sin tocar el disco. Saber si
una ruta existe es trabajo del port `HCDWorkspace.PathExists`, que no sale de
la raíz del proyecto; el caso de uso pasa al dominio la lista de las que faltan.

**Una sesión por conversación de agente (HCD-036).** Antes había una única
sesión activa por proyecto, y dos agentes trabajando a la vez se la quitaban.
Ahora:

- `sessions.conversation_id` (esquema 10, aditivo) ata cada sesión a su
  conversación. `SessionRepository`, `DeliveryLogRepository` y
  `DeliveredBlocksRepository` reciben un `ports.ConversationResolver` con
  `WithConversation`, así que los llamadores de `Active(project)` no cambian.
- `adapters/secondary/hostbind` sigue el patrón hostbind de engram. Un hook
  publica «pid del proceso host → conversación» en
  `projects/<clave>/hostbind/<pid>.json`, guardando también la hora de arranque
  del proceso para que un PID reutilizado no herede nada. El MCP y la CLI lo
  encuentran recorriendo sus procesos ancestros.
- `hostbind.Resolver` decide en este orden: el `session_id` del hook, el
  enlace del host, `GOMEMORY_CONVERSATION_ID` (`hostbind.ConversationEnv`, el
  respaldo de los sandboxes que no permiten `ps`, ADM-14) y, solo en la CLI y
  la TUI, `GOMEMORY_TERMINAL` (`hostbind.TerminalID`, id `terminal-<valor>`).
  Si `ps` falla, `psInfo` devuelve el error y el enlace no se publica ni se
  lee: nunca se reutiliza un PID sin verificar. Sin ninguno, el proceso usa
  la sesión de proyecto con `conversation_id IS NULL`, que nunca es la de un
  agente identificado. Hasta la v2.49.2 la CLI se identificaba por su TTY; eso
  la separaba del MCP y de los hooks, que no tienen terminal y no veían su
  sesión (HCD-048). `conversationFor` en `infrastructure/container.go` es el
  único sitio que asigna el id local.
- El estado por turno de `.memory/` se guarda en
  `.memory/conversations/<hash del id>/` (`perConversationPath` en
  `adapters/primary/cli/conversation.go`).
- El MCP abre su sesión en segundo plano y espera unos segundos a que aparezca
  el enlace. Si la abriera de inmediato, chocaría con el SessionStart de su
  propio host y quedaría una sesión huérfana.

## Arranque recortado y enlace del host en Windows (HCD-037 y HCD-038)

**Lo que el arranque entrega de verdad (HCD-037).** `domain.FitHookOutput`
ajusta las salidas de los hooks al tope del canal. `cutAtParagraph` también
corta justo antes de una entrada de lista (`- `). Antes solo cortaba entre
párrafos, y una sección de memorias, que es un único párrafo, se perdía entera.
Cuando el arranque se recorta, `entregaContextoDeArranque`
(`adapters/primary/cli/cmd_hook.go`) repite el mismo ajuste con
`arranqueSections`, la función que también usa `hookSessionStart`, y pasa lo
emitido a `SessionDelta.MarkVisible`. Este anota en `delivered_blocks` solo las
unidades del documento crudo que aparecen completas en lo emitido. Antes de
comparar normaliza los espacios igual que la compresión estructural, porque en
nivel max la sangría se colapsa. El hash del canal `context` no se registra:
`get_plan_context` lo usaría para suprimir un documento que el agente no
recibió entero.

**`psInfo` por plataforma (HCD-038).** El recorrido de ancestros de
`hostbind` necesita el padre, la hora de arranque y el nombre de cada proceso.
`ps_unix.go` los saca de `ps`, y `ps_windows.go` de `syscall`: el padre y el
ejecutable con `CreateToolhelp32Snapshot` y la hora de arranque con
`GetProcessTimes`. Si el padre se creó después que el hijo, se trata como un
PID reutilizado y el proceso queda huérfano. `isShell` reconoce los shells
intermedios de Windows (`cmd`, `powershell`, `pwsh`) con su ruta `\` y su
extensión `.exe`.

## Borrado con reintento, primer prompt corto y llamadas pendientes (HCD-039 a HCD-041)

**`atomicfs.Remove` (HCD-039).** `retireLocalCopy` ejecuta la copia local con
`version` para saber si es de gomemory y la borra justo después con
`removeBinaryFile`. En Windows el ejecutable recién usado puede seguir
bloqueado un instante, y `os.Remove` fallaba con «being used by another
process». `atomicfs.Remove` reintenta los errores 5, 32 y 33 durante 2
segundos como máximo. Usa `retry`, el mismo bucle que ya tenía el reemplazo
de archivos en Windows, que ahora vive en `remove.go`. Fuera de Windows
ningún error cuenta como transitorio y `Remove` es `os.Remove`.

**Recordatorio corto (HCD-040).** `memoryProtocolReminder`
(`adapters/primary/cli/cmd_hook.go`) cierra el primer prompt, `get_context` y
`get_plan_context`. Cada regla va en una o dos frases y el grafo externo usa
`domain.CodeRetrievalPolicyShort`. `buildIntegrationBlock`, las instrucciones
MCP, conserva la larga, `domain.CodeRetrievalPolicy`, a través de la clave
`code_retrieval_policy` del catálogo; en `es` coincide con la constante, y
`TestMCPInitialize_EntregaPoliticaCanonica` lo comprueba. Las dos constantes viven
en `domain/code_retrieval_policy.go`: si cambia la prioridad, cambian las dos y
las claves `code_retrieval_policy` de cada idioma.
`TestPrimerPrompt_CabeEnElTope` fija el tope en 3.000 caracteres sin Octopus
y 4.000 con él.

**Llamadas pendientes (HCD-041).** `indexFilesInternal`
(`application/usecases/index_project.go`) tiene ahora tres pasadas. La
primera guarda los nodos de cada archivo. La segunda resuelve sus aristas, y
`resolveEdges` devuelve también las llamadas que no encontraron destino, que
se guardan en `code_pending_calls`. La tercera busca las pendientes hacia los
nombres que acaban de aparecer, las resuelve con `resolveIdentCall` y
`resolveSelectorCall` y las inserta con `ResolvePendingCalls`. Esa función
añade aristas con el `src_file_id` del archivo que llama sin borrar las demás,
a diferencia de `InsertEdges`. `ReplaceFileNodes` y `DeleteCodeFile` borran
las pendientes del archivo junto con sus nodos. Con esto se cierra el límite
que había dejado HCD-029.

## Historial de decisiones, subagente splash y resiliencia de hooks (HCD-046 a HCD-054)

**Fichas de decisiones y tabla `memory_files` (HCD-046).** Antes cada paso del motor dejaba una memoria suelta en la base de datos. Ahora cada unidad conserva una única ficha viva con clave `hcd/HCD-NNN` que se actualiza en cada cambio de estado, y cada auditoría de `docs/audits/` mantiene su propia ficha `audit/<archivo>`. La tabla `memory_files` (esquema 12) indexa los archivos citados en cada ficha; cuando el agente va a editar un archivo, `get_context` recupera las decisiones previas asociadas. `mem hcd index` genera el índice histórico de forma acumulativa y la herramienta MCP `hcd_history` expone las consultas para los agentes.

**Subagente `splash` sin memoria (HCD-047 y HCD-051).** Para evitar el sesgo de confirmación al revisar documentos y propuestas técnicas, `splash` arranca con contexto cero (el modelo del pez dorado frente al modelo del elefante). No recibe memorias del proyecto ni herramientas MCP, y solo puede leer archivos locales con `read`, `grep` y `glob`. `SubagentStart` omite el contexto en Claude Code (`~/.claude/agents/splash.md`), el plugin de OpenCode intercepta la sesión hija, agy aísla el MCP con `inheritMcp: false` y Codex usa `spawn_agent` con `fork_turns: "none"`. En la ceremonia completa de HCD, `/hcd-approve` ofrece lanzar `splash` sobre el documento de la unidad antes de pedir la aprobación formal; los hallazgos de tipo Blocker detienen la cita hasta su resolución.

**Rutas de configuración en `analyze` (HCD-052).** Un documento de unidad suele citar rutas del entorno del usuario bajo `~/.claude/`, `~/.codex/` o `~/.gemini/`. `RepoMissingPaths` en `domain/hcd_lens.go` las descarta de la comprobación de archivos inexistentes para no generar falsos positivos `PATH-MISSING`. `CitedPaths` las conserva para mantener los enlaces en el grafo.

**Métodos MCP y nombres cortos en `analyze` (HCD-074).** `RepoMissingPaths` recibe también la lista de `CitedPaths`. Con ella descarta dos ausencias más: un método MCP sin extensión, como `resources/templates/list`, y un nombre de archivo sin directorio, como `cmd_mcp.go`, cuando el documento cita en otro lugar la ruta completa de ese archivo. Si esa ruta completa también falta, el aviso sale de ella.

**Métodos MCP como lista exacta (HCD-075).** Todo lo que llega a `RepoMissingPaths` está ausente, así que cada descarte quita un aviso. HCD-074 descartaba cualquier ruta sin extensión que empezara por un namespace MCP, y con eso ocultaba archivos y directorios ausentes bajo `tools/`, `server/` o `resources/`. Desde HCD-075 el descarte usa `mcpMethodPaths`, la lista exacta de métodos con dos barras o más, que son los únicos que `pathLike` toma por rutas.

**Presupuesto y concesiones en `tool-output` (HCD-053 y HCD-054).** El hook `tool-output` comprime respuestas JSON ordenando los campos alfabéticamente para que la nota de recuperación aparezca de forma determinista en el primer campo. `runToolOutputBudget` anota la pista como mostrada solo si la salida se entrega dentro de los 150 ms del presupuesto. Si el proceso supera el plazo, `toolOutputCompress` descarta la salida y omite la llamada a `GrantAutomaticOriginals`, de modo que no se conceden referencias de almacenamiento que el agente nunca llegó a recibir.

## Comprobación HCD en el protocolo y señales de plan en agy (v2.71.0)

**Protocolo y método de plan (HCD-100).** El párrafo HCD vive en `infrastructure/templates/locales/{es,en}/get_context.md.tmpl`, en el respaldo `memoryProtocolReminder` (`adapters/primary/cli/cmd_hook.go`) y en la sección «Unidades HCD» de las instrucciones MCP (`infrastructure/templates/locales/{es,en}/mcp_instructions.md.tmpl`, que renderiza `buildIntegrationBlock` en `adapters/primary/cli/cmd_install.go`; HCD-101). La sección 7 del método de plan (`infrastructure/templates/atomic-plan-method.md` y sus copias por idioma) pide la misma comprobación al aprobarse el plan. Es una instrucción: ningún hook bloquea la edición sin unidad.

**Señales de agy (HCD-099).** agy no envía `permission_mode`. `planAgyHookFor` (`adapters/primary/cli/hook_agy.go`) lo fija a `plan` cuando el primer `PreInvocation` del turno empieza por `/plan` o `/grill-me` seguido de fin o espacio (`agyPlanCommand`; HCD-101 lo ancló al inicio para que una ruta como `/plan.md` o una mención no gaste la entrega única), y marca `agy_artifact_approved` cuando el prompt empieza por `[Approved]`. Con esa marca, `agyApprovalGateSection` añade la sección `hcd_gate`, que en el primer prompt (`firstPromptPlanSections`) y en los siguientes sustituye al recordatorio genérico de plan. `user-prompt-submit` se invoca con `--agent agy` y `firstPromptBootstrap` usa `buildAgyToolBootstrap`, sin `ToolSearch`. Los `PreInvocation` posteriores del turno llaman a `mem hook nudge --only=save`; un `PreToolUse` de `ask_question` llama a `--only=decision` y deja el aviso en la cola por conversación (`agyPendingStore`), que se entrega en el siguiente `PreInvocation`; `push` descarta un texto que ya está en la cola (HCD-101). `InspectAgyEntry` (`adapters/primary/setup/agy_setup.go`) reutiliza `agyExpandWired` para dar `outdated` cuando `hooks.json` no cubre el contrato del instalador. `nudgeKinds` decide qué avisos evalúa `hookNudge`, para no consumir el debounce de los que no se pidieron.

**Telemetría de plan (HCD-100).** `planEntryFromPromptFor` registra `plan_entry` con el agente de `promptHookAgent` (`--agent` o el del dialecto); `hook plan-entered` sigue registrándose como `claude`.

## Rectificación de rojos y arranque de Codex (v2.63.0)

El evento `red_attempt_correction` se guarda en `hcd_evidence` con `command` apuntando al ID del intento original y sin tareas marcadas. `HCDState.RedAttemptCorrection` lo reconoce solo si el intento era `--expect-fail`, pasó, el evento es posterior, trae motivo, cita y cliente y no marca tareas. `HCD.RectifyRed` lo añade sin tocar la evidencia original y `toResponse` publica `unobserved_red_attempts` con `rectified` en `mem hcd show --json`. El evento no cuenta como verde ni como rojo observado, así que no sustituye la reproducción fallida que exige el primer intento de un `fix`.

`sessionStartLimit` en `adapters/primary/cli/hook_budget.go` baja el tope del arranque solo cuando el hook se invoca con `--agent codex` y `.memory/settings.json` fija `codex_context_budget` por debajo del límite del canal. El dialecto shell de Codex usa un mapa exacto de versiones verificadas, 0.166.0 y 0.167.0; `CodexShellFeedbackSupported` se comprueba en cada ejecución y `mem doctor` informa del estado sin extrapolar a versiones nuevas. La compresión cubre salidas de Bash, no salidas MCP de terceros.

## Primer prompt y recordatorio de plan en Codex (v2.64.0)

`hookUserPromptSubmit` identifica Codex por `--agent codex` (`hookAgentFlag`), no por el dialecto: no está garantizado que solo Codex envíe `--emit=json`. `firstPromptBootstrap` elige `buildCodexToolBootstrap` para Codex y `buildMemoryToolBootstrap` para el resto. `subsequentPlanReminder` (`adapters/primary/cli/codex_plan_signal.go`) decide el recordatorio de los prompts posteriores: Claude Code y Codex con señal verificada usan `claimPlanReminder`; Codex sin señal usa `claimKeywordPlanReminder`, con la ventana en el marcador por conversación `.plan-keyword-window`; los demás dialectos lo reciben en cada turno. La señal depende de `codexPlanSignalVersions` en `adapters/primary/setup/codex_shell_feedback.go`, vacía tras la sonda de 0.167.0; con la lista vacía no se consulta `codex --version`. `planEntryPayloadFor` quita `permission_mode` en Codex sin señal antes de `planEntryFromPrompt`. `postCompactPlanMarkers` y `perTurnStatePaths` borran la ventana al compactar y al empezar conversación. En la tabla `codexGomemoryHooks`, `user-prompt-submit` declara `Agent: "codex"`; `inspectCodexPlanEntry` da `StateOutdated` al hook presente sin esa opción y `CodexHookPresente` acepta `--agent codex` y `--agent=codex`.

## Ajustes entre versiones y procedencia de skills (v2.65.0)

**Escritura de `settings.json` (HCD-079).** `WriteSettings` (`adapters/secondary/persistence/settings.go`) es el único escritor del archivo; la CLI, la TUI y socratica llegan a él por `SettingsRepository.Write`. Sobre un archivo existente, `settingsContent` lo lee dos veces, como mapa de claves crudas y como `Settings`, y normaliza el struct con `normalizeSettings`, la misma función que usa `ReadSettings`. Compara clave a clave lo que recibe con esa lectura y solo sobrescribe o borra las claves que difieren; las demás, incluidas las que el struct no conoce, conservan el valor crudo del archivo. `ajustesRetirados` lista las claves que gomemory dejó de usar y que se purgan al guardar. Si el archivo no es un objeto JSON o no encaja en `Settings`, devuelve un error con la ruta y no escribe. `writeSettingsFileAtomic` escribe en un temporal del mismo directorio, hace `fsync`, renombra y sincroniza el directorio; si `settings.json` es un enlace, resuelve su destino antes. El caso límite aceptado es un valor que esta versión normaliza y que el comando pide igual al normalizado: no se detecta como cambio y se conserva el original.

**Marca de procedencia de skills (HCD-079).** `InstallAgentSkill` y `writeGlobalWrapper` llaman a `writeSkillMark` (`adapters/primary/setup/skill_mark.go`) después de escribir la `SKILL.md`, también cuando el contenido no cambió, para reparar una marca ausente u obsoleta. La marca `.gomemory-skill.json` va en la carpeta de la skill sin resolver enlaces y no se añade a las rutas escritas. `SkillMarkIntact` es la implementación de referencia del lector: carpeta que no sea un enlace, marca de 4 KiB como máximo, `schema` numérico de valor exactamente 1, `skill` igual al nombre de la carpeta y `sha256` de 64 hexadecimales en minúsculas igual al hash de la `SKILL.md` leída a través de su enlace. pi-gomemory replica esas reglas (su HCD-095). El contrato completo está en `hcd/HCD-079-ajustes-y-skills-robustos-ante-versiones.md`.

**Desinstalación de las skills HCD (HCD-080).** `setup.HCDSkillNames` es la lista única de skills HCD: `installHCDSkills` la usa para instalar y `globalSkillNames` la incluye, de modo que `GlobalGeneratedArtifacts` enumera sus carpetas en todos los destinos y los comandos `~/.config/opencode/commands/<skill>.md`.

## Rama de trabajo y commit sugeridos por HCD (v2.67.0)

**Dominio (HCD-089).** `domain/hcd_branch.go` reúne las reglas puras. `SuggestedBranch` arma `<prefijo>/HCD-NNN-<slug>` con `branchPrefixByKind`. `IsProtectedBranch` compara con la lista del proyecto o, si está vacía, con `DefaultProtectedBranches` (`main`, `master` y `develop`). `BranchWarning`, `CloseCommitAdvice` y `HCDNoGitWarning` componen los avisos, y `commitTypeByKind` da el tipo Conventional del commit.

**Comandos seguros (HCD-090).** El texto de los avisos lo ejecuta un agente tras confirmarlo la persona, así que es una frontera de confianza. `shellQuote` cita cada argumento variable (el `-m` entero, la rama de `git switch -c` y la de `git push`) entre comillas simples sin dejar nunca una barra invertida dentro: la comilla simple se escribe `'"'"'` y la barra invertida `'"\\"'`, para que signifique lo mismo en sh, bash, zsh con `RC_QUOTES` y fish. El título pasa antes por `ProtectHCDField` y por `markdownSafeTitle`, que cambia comillas invertidas y saltos de línea para que cada comando quede en un solo fragmento de código. `SuggestedBranch` descarta un slug fuera de `[a-z0-9-]` y sugiere `<prefijo>/HCD-NNN`. `IsSafeBranchName` acepta una rama solo si no está vacía, `ProtectHCDField` la deja igual, cumple `[A-Za-z0-9._/-]` y no empieza por `-` ni contiene `..`; la lista excluye también el `+` inicial, que `git push` leería como refspec forzado. Una rama protegida no apta no se nombra en `BranchWarning` ni en `HCDProtectedBranchEditWarning`. En el cierre, si la rama actual no es apta, está protegida o vacía, `CloseCommitAdvice` encadena `git switch -c` de la rama sugerida con `&&` al commit y hace `push` de esa rama. El canario `TestHCD090ShellCanary` ejecuta cada fragmento con un `git` falso en los shells instalados.

**Lectura de git.** `HCDWorkspace.GitState` devuelve `domain.GitState`: si hay repositorio, la rama y si hay cambios fuera de `hcd/`. `hcdfiles.Workspace` lo implementa con `rev-parse`, `symbolic-ref` y `status --porcelain -z`, todos de solo lectura. Un renombrado o una copia ocupa dos registros, destino y origen, y solo cuenta como cambio si alguna de las dos rutas queda fuera de `hcd/` (HCD-091). `HCD.branchWarnings` añade el aviso en `show` solo a las unidades activas, y `HCD.closeAdvice` añade la sugerencia de commit tras un cierre correcto. Si falla la lectura de git, la respuesta sale sin el aviso. El motor no ejecuta ningún comando de git que escriba.

**Configuración y hook.** `protected_branches` viaja en `Settings` y `ports.SettingsData`. `NewContainer` lo pasa a `HCD.ConfigureBranches`, y `mem settings --protected-branches` lo escribe. En el hook pre-edición, `hcdEditOnProtectedBranch` lee la rama con `gitHeadBranch`, que abre `.git/HEAD` o sigue el `gitdir:` de un worktree sin lanzar git, y emite `HCDProtectedBranchEditWarning` una vez por rama y sesión con la clave `hcd:protected-branch:<hash>` (HCD-091), donde `<hash>` son los 16 primeros hexadecimales del SHA-256 de la rama: el estado de la sesión no guarda el nombre y la clave cumple `expandEpisodeKeyRe`.

## Canales sin corrección automática y series de agy comprobadas (v2.66.5)

**`NoRemedy` (HCD-088).** `domain.ActivationChannel` tiene `NoRemedy`: el canal cuenta como problema, pero ningún comando de gomemory lo corrige. `buildFixPlan` lo salta para que el plan de `--fix` converja, `CmdDoctor` no le asigna `remedio` en `--json` y `printDoctorRemedies` lo lista bajo «Sin corrección automática».

**Series de agy.** `agyVerifiedSeries` (`adapters/primary/setup/agy_setup.go`) enumera las series mayor.menor cuyo contrato de hooks se observó en una sesión real, cada una con la ruta de su evidencia: la 1.4 (HCD-015), la 1.5 (HCD-100, `docs/evidence/hcd100/agy-1.5.28.md`) y la 1.6 (HCD-118, `docs/evidence/hcd118/agy-1.6.0.md`). `agyInstalledVersion` espera hasta 2 s a `agy --version`, porque en un arranque en frío supera los 500 ms. `isAgyVersionCompatible` acepta los parches de esas series. `InspectAgyEntry` marca `outdated` y `NoRemedy` cualquier otra versión, con un detalle que nombra las series comprobadas. Un grupo de hooks manual sigue `outdated` sin `NoRemedy`, porque `mem install --agents agy` lo corrige.

## Índice de búsqueda de memorias reconciliable (v2.66.4)

**Guardar sin bloquear (HCD-087).** `upsertMemorySearch` y `upsertMemorySearchTx` (`adapters/secondary/persistence/memory.go`) devuelven el error de `memory_search`, pero `insertMemory`, `UpdateMemoryContent` e `ImportMemory` no bloquean el guardado por él (Q1). `writeMemorySearchTx` es el punto de inyección de las pruebas.

**Reconciliación.** `reconcileSearchIndex` (`search_index_reconcile.go`) compara `memories` con el índice por `rowid = memories.id`. En modo `dryRun` cuenta las memorias que faltan o están desfasadas. En modo de reparación, borra la fila por `rowid` o `memory_id` y la reinserta. Sin FTS5 devuelve `0`. `OptimizeStorage` cuenta las divergencias en la fase de detección y las repara dentro de su transacción (`SearchIndexRepaired`).

**Diagnóstico (v2.66.6).** `withSearchIndex` consulta `MaintenanceRepository.ReconcileSearchIndex` en modo `dryRun`. Cuenta un problema si detecta divergencia o si falla la comprobación. Ante un fallo, conserva la causa en `search_index.error`. `searchIndexFixStep` solo ofrece reindexar si la comprobación confirma una divergencia.

## Diagnóstico de compresión sin purga (v2.66.3)

**Sonda de escritura (HCD-086).** `ports.OriginalStoreRepository` tiene `CheckWritable(ctx) error`. La implementación SQLite (`adapters/secondary/persistence/compression_originals.go`) abre una transacción, ejecuta `DELETE FROM compression_originals WHERE 0`, que no toca filas pero exige el bloqueo de escritura, y la revierte. `buildDoctorCompression` la usa para `store_writable`; ya no llama a `Purge`, que borra caducados y expulsa por LRU. `Purge` queda en `Put`, `mem pack purge` y el paso confirmado de `mem doctor --fix`.

## Instincts sin comandos crudos y con procedencia Git (v2.66.1)

**Patrón canónico (HCD-084).** `domain.CommandInstinctPattern` devuelve la clave y la etiqueta a la vez. `observationParts` solo añade el subcomando si figura en `instinctSubcommands` para ese binario, y una clave de más de 80 caracteres se descarta en vez de recortarse. `Instincts.Observe` guarda esa etiqueta como `Sample` del comando.

**Recibo entre PreTool y PostTool.** `runHookExpand` calcula `instinctReceiptPath` con el agente, la sesión y el identificador de la invocación. En `PreTool` lo escribe con `O_EXCL` si no hubo bloqueo y, con las reglas activas, solo si `ExpandOutcome.InstinctShellChecked` es cierto y `NativeRestricted` es falso. `NativeRestricted` lo marca `RuleResult` en las reglas de herramientas nativas, gane o no la regla. En `PostTool` el comando se sustituye por la etiqueta de `takeInstinctReceipt`, que borra el recibo para que solo lo use un evento; sin recibo se retira la acción `ActionInstinctsObserve`. `purgeExpandMarkers` limpia los recibos caducados.

**Origen verificado.** `persistence.InstinctGitCommonDir` acepta una raíz si `.git` (directorio o archivo `gitdir:`) lleva a un `HEAD` válido y a un directorio común con `objects` y `refs` o `reftable`, y devuelve su ruta física. `instinctCommandOrigin` (`infrastructure/container.go`) guarda como `CommandOrigin` el prefijo `git:` y el SHA-256 de esa ruta. Devuelve vacío en las raíces temporales que detecta `isInstinctTemporaryRoot`: el temporal del proceso, `/tmp` y `/var/tmp` en Unix, y `%LOCALAPPDATA%\Temp` y `%SystemRoot%\Temp` en Windows. `FoldPending` anula el origen de las observaciones que no coinciden con el actual, y `syncCommandEvidence` copia la instantánea local de `instinct_command_evidence` al registro global. Los comandos ya no pasan por `RecordProject`.

## Retención del almacén e historial al día (v2.66.0)

**Entregas por sesión (HCD-081).** `EndSession` (`adapters/secondary/persistence/session.go`) cierra la sesión y borra sus filas de `delivered_blocks` y `context_deliveries` en una transacción. Si fallan la apertura (punto de inyección `beginEndSessionTx`), el borrado o la confirmación, revierte y cierra con el `UPDATE` suelto de siempre; tras un fallo de confirmación, una sesión que ya tiene `ended_at` cuenta como cerrada. `barrerEntregasHuerfanas` (`orphan_deliveries.go`) retira las filas cuya sesión no está abierta: corre una vez tras confirmar la migración al esquema 15, fuera de su transacción y antes de `limpiezaUnica`, y en `OptimizeStorage`, que lo cuenta en `OrphanDeliveriesCleaned`.

**Comandos conocidos (HCD-081).** `cli.IsCommand` es la lista de comandos del despachador más `code-refresh`. `main` despacha sin abrir la base todo comando que no conoce, y el despachador da el error de siempre. Una prueba lee con `go/parser` los `case` de `cli.Run` y exige que estén en la lista.

**Stores vacíos (HCD-081 y HCD-083).** `FindEmptyStores` (`adapters/secondary/persistence/empty_stores.go`) recorre `DataHome/projects/` y descarta el proyecto actual, los stores con archivo `root` y los que cambiaron en `EmptyStoreMinAge` (7 días, mirando `mem.db` y `-wal`; una fecha futura cuenta como reciente). Abre cada base con `sqliteReadOnlyDSN`: `immutable=1` si el WAL está vacío y `mode=ro` si tiene contenido. Un store solo es retirable si toda tabla con filas está en `tablasIgnorables`. `RetireEmptyStores` toma, en Unix, el bloqueo exclusivo del byte DMS 128 de `mem.db-shm` (`empty_stores_lock_unix.go`) y lo mantiene hasta borrar; vuelve a comprobar las fechas, renombra a `DataHome/retiring/<clave>-<aleatorio>` y borra. En Windows, modernc abre los archivos sin `FILE_SHARE_DELETE`, así que renombrar una base abierta falla y el store queda en uso. Desde la v2.66.2 (HCD-085), `retirarStore` devuelve aparte el error del renombrado y `RetireResult.RenameErrors` lo guarda por clave; el store sigue en `InUse` y `gcEmptyStores` muestra la causa. La guía `TestSQLiteOpen_OnlyThroughSqliteDSN` admite `sqliteReadOnlyDSN` como segunda forma de apertura.

**Historial al consultarlo (HCD-082).** `IndexHistory.Refresh` es `run(apply, sin retirar)`: crea y actualiza fichas y no borra memorias de pasos. `HistoryQuery.Refresh` lo llama con mejor esfuerzo antes de `List` y desde `buildPlanContextDocFull`, que comparten la CLI y el servidor MCP. `domain.ValidClarificationAnswer` rechaza en `HCD.Clarify` una respuesta que solo nombra una opción.

## Cableado de agy en expand e idioma del proyecto (HCD-055 y HCD-056)

**Diagnóstico y retiro de `agy` en `mem expand` (HCD-055).** `CheckExpandWiring` y `RemoveExpandHooks` en `adapters/primary/setup/expand_wiring.go` leen y limpian también `~/.gemini/settings.json` para Antigravity CLI (`agy`). `mem expand status` muestra `agy ✓/✗` en texto e incluye `wiring.agy` en `--json`, comprobando que el grupo `gomemory-lifecycle` esté habilitado y registre los cinco eventos (`SessionStart`, `PreInvocation`, `PreToolUse`, `PostToolUse` y `Stop`) con los comandos y matchers que escribe el instalador.

**Catálogo de idiomas y `mem lang` (HCD-056).** El paquete `domain/i18n` y el puerto `ports.LocaleCatalog` (`application/ports/i18n.go`) definen `Language`, `LocaleMeta`, `DefaultLanguage` (`"es"`) y las operaciones `Supports`, `SupportedCodes`, `Get` y `GetTemplate`. El adaptador `adapters/secondary/i18n` recorre `infrastructure/templates/locales/<código>/` en el `embed.FS` y carga `meta.json`, `messages.json`, `get_context.md.tmpl`, `atomic_plan.md.tmpl` y `mcp_instructions.md.tmpl` (las instrucciones MCP; `newMCPServer` elige el idioma con `SettingsRepo.Read(root).Language` al construir el servidor, HCD-101), volviendo a `"es"` cuando falta una clave o se pide un idioma desconocido. Para no mutar el `Builder` compartido de `deps.ContextBuilder` en llamadas MCP concurrentes, `(*Builder).WithLanguage` y `contextBuilderForLang` crean una copia superficial por llamada; si `Builder.Language` está vacío, `Build()` lee el idioma desde `.memory/settings.json`. En `cmd_plan_context.go`, `isContextDocumentHeader` consulta todos los títulos de idioma del catálogo para no duplicar la cabecera, y `SetLanguageValidator` en `adapters/secondary/persistence/settings.go` normaliza a `"es"` cualquier código no soportado al leer `.memory/settings.json` (al guardar, un idioma que el comando no cambió se conserva tal cual desde HCD-079).

## Renombre de unidades HCD y Constitución 2.2.0 (2.55)

**Renombre seguro y reconciliación en `Show` (HCD-058).** `HCD.Rename` (`application/usecases/hcd.go`) cambia el título, `slug`, `doc_path`, el archivo `hcd/<ID>-<slug>.md` (mediante `Workspace.MoveDoc`, que rechaza destinos existentes y symlinks) y la cabecera `# título` (`domain.ReplaceUnitTitle`), en unidades activas, cerradas o canceladas, sin alterar foco, evidencia ni aprobaciones. Los saltos de línea en el título se colapsan para impedir inyecciones de secciones Markdown. `DecisionHistoryRepository.RetargetPath` actualiza en una transacción `memories.filepath` y `memory_files.path` para el proyecto, evitando duplicados con `UPDATE OR IGNORE` y propagando cualquier fallo en `HCD.retarget`. Si el documento se movió o se editó `# título` manualmente fuera del motor, `HCD.Show` (`loadDoc` y `findDoc`) localiza el único archivo `hcd/<ID>-*.md`, adopta ruta y título y reapunta las memorias vinculadas; si hay más de un candidato, detiene la lectura informando la ambigüedad.

**Constitución Técnica 2.2.0.** `infrastructure/templates/speckit-constitution-gen.md` incorpora la subsección `§3.1 Principios SOLID` con reglas verificables por capa y `domain/seed.go` actualiza `DefaultSHA256` conservando la huella de la 2.1.1 en `PreviousDefaultSHA256` para actualización automática de copias sin editar.
