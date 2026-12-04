# Codex sin instrucciones inejecutables ni recordatorio de plan repetido

ID: HCD-077
Tipo: technical
Carril: full
Motivo: Decisiones interdependientes: bootstrap propio de Codex con migración de su hook, y revisión de FR-006 de la feature 019 y FR-008 de la 035 (recordatorio de plan en cada turno para agentes sin señal de entrada)

## Intención
Que Codex reciba en user-prompt-submit solo instrucciones que puede ejecutar y deje de acumular el recordatorio de plan en cada turno, con medición antes/después (referencia: 3 455 caracteres en el turno 1, medidos con 2.62.2 el 2026-12-03 en HCD-076, de los que unos 1 000 son la parte inejecutable del bootstrap (`ToolSearch` y su línea `select:`); y 297 por turno en los turnos 2 y siguientes, medidos con 2.63.0 el 2026-12-04) y sin cambiar Claude Code, OpenCode ni agy

## Contexto y evidencia previa
- Línea base de HCD-076 (`docs/evidence/hcd076/baseline.md`): en Codex 0.167.0 `mem hook user-prompt-submit` entrega en el primer prompt 3 455 caracteres, el 61 % del arranque medido. HCD-076 los describió como «sin efecto en ese host», pero el desglose del 2026-12-04 (2.63.0, ajustes por defecto) muestra que solo unos 1 300 son el bootstrap de Claude Code («PRIMERA ACCIÓN — ejecuta este ToolSearch…» con una línea `select:` de unos 1 000 caracteres), que Codex no puede ejecutar (`buildMemoryToolBootstrap`, `adapters/primary/cli/cmd_hook.go`). De esos 1 300, unos 300 son las líneas que piden `get_context()` y `get_plan_context()`, que sí valen y se conservan en el bootstrap de Codex. El resto del turno es el recordatorio del protocolo de memoria y el de modo plan, que sí valen en Codex y se conservan. El ahorro esperable en el turno 1 ronda, por tanto, los 1 000 caracteres, no los 3 455.
- Los nombres `mcp__gomemory__…` sí son ejecutables en Codex: en la sesión más reciente de `~/.codex/sessions` (2026-12-04) el modelo llama `tools.mcp__gomemory__get_context`, `get_plan_context`, `save_memory`, `search_code` y `end_session` desde `exec`, y Codex registra `McpToolCall` con `server: gomemory`. Lo inejecutable es la sintaxis `ToolSearch`/`select:` de Claude Code, no el prefijo. Por eso la regla de Octopus, que nombra `mcp__gomemory__octopus_route_task`, puede seguir en el bootstrap de Codex y en los turnos posteriores.
- Medición del 2026-12-04 (memoria 2362), con mem 2.63.0 y el mismo comando que instala `setup-mcp`: en los turnos 2 a 10 se entregan 297 caracteres por turno, y todos son el recordatorio de modo plan. El nudge de guardado suma 287 caracteres como mucho una vez cada 15 minutos. `expand prompt` entrega 0 caracteres con prompts normales.
- El recordatorio se repite porque `hookUserPromptSubmit` lo emite en cada turno cuando el dialecto no es `claude` (`dialect != dialectClaude || claimPlanReminder`). agy también pasa por esa condición (`--emit=agy`); OpenCode no, porque recibe el recordatorio por `mem hook nudge` (`hookNudge`, `infrastructure/plugin/opencode/gomemory.ts`). Así lo mandan la feature 019, FR-006 («donde no exista [señal], DEBE emitir el disparador en cada turno»), y la feature 035, FR-008 («En los agentes sin esa señal (Codex, OpenCode), MUST seguir emitiéndose en cada turno (FR-003/FR-006 de la feature 019, vigentes para ellos)»). Esta unidad revisa esos dos requisitos solo para Codex y explica por qué: el recordatorio se acumula en el historial y la premisa «Codex no tiene señal» puede haber cambiado.
- El binario de Codex 0.167.0 declara en el esquema `user-prompt-submit.command.input` un campo `permission_mode` con el valor `plan` en su enumeración, y tiene modos de colaboración `Default` y `Plan`. No está comprobado que Codex envíe `permission_mode: "plan"` al hook cuando el usuario está en modo Plan: el campo podría reflejar la política de aprobación y no el modo de colaboración. Si lo envía, `planEntryFromPrompt` (que no depende del dialecto) ya entrega hoy el documento de plan una vez por sesión.
- El hook `SessionStart` de Codex ya se instala con `--agent codex` (HCD-076, `codexGomemoryHooks` en `adapters/primary/setup/codex_setup.go`). El de `UserPromptSubmit` todavía no.
- HCD-076 decidió que `codex_context_budget` solo afecta a `session-start`. Esta unidad no lo amplía: la medición 4.1 (memoria 2362, 2026-12-04; la tarea 4.1 del plan previo a esta unidad) mostró que recortar secciones de 297 caracteres no ahorra nada.
- Las cifras de partida no son homogéneas (3 455 caracteres con 2.62.2 en HCD-076; 297 por turno con 2.63.0 en la memoria 2362, sin arnés versionado). Esta unidad vuelve a medir el «antes» con 2.63.0 y un script versionado en `docs/evidence/hcd077/`.

## Alcance
Incluido: bootstrap y recordatorio de plan propios de Codex en user-prompt-submit, su migración y diagnóstico, la sonda de permission_mode y la medición antes/después.
- Un bootstrap propio de Codex para el primer prompt, con la misma intención que el actual (cargar la memoria con `get_context()` y llamar a `get_plan_context()` antes de planificar, más la regla de Octopus si está activa), sin `ToolSearch` y sin `select:`, de 350 caracteres como máximo con Octopus apagado.
- `setup-mcp` instala y migra el hook `UserPromptSubmit` de Codex con `--agent codex`, conserva la ruta del binario y es idempotente. Reescribir el comando invalida el `trusted_hash` de ese hook y Codex vuelve a pedir autorización; el instalador ya avisa de ello (`ensureCodexGomemoryHooks`) y ese aviso debe salir también para este hook. `mem doctor` y `inspectCodexPlanEntry` siguen reconociendo el hook migrado.
- `mem doctor` marca como desactualizado (`StateOutdated`) el hook `UserPromptSubmit` de Codex presente sin `--agent codex` y da el comando que lo arregla, `mem setup-mcp --scope global --agents codex` (Q3). Hoy `inspectCodexPlanEntry` solo distingue presente o ausente (`StateMissing`), y al declarar `Agent: "codex"` en la tabla el hook antiguo pasaría a «falta el hook»; por eso el cambio de `inspectCodexPlanEntry` es obligatorio, no condicional como sugería el inciso de Q3.
- `hookUserPromptSubmit` elige la variante de Codex (bootstrap y política del recordatorio) solo con `--agent codex`, leído con `hookAgentFlag`. La atribución que ya hace `agentOfDialect(dialectJSON)` a `"codex"` para Socrática, guardas y recortes no cambia: decide a quién se atribuye un evento, no qué texto se emite. Se exige la opción explícita porque no está garantizado que solo Codex envíe `--emit=json`.
- Nueva política del recordatorio de modo plan en Codex, que sustituye a la emisión en cada turno (Q1): igual que Claude Code, al inicio de la conversación, tras compactar y cuando llegue `permission_mode: "plan"`; en ese último caso, como en Claude, la primera entrada a plan entrega el documento de `planEntryFromPrompt` (una vez por sesión) y las reentradas en la misma conversación reciben el recordatorio una vez vía `claimPlanReminder`.
- Las dos ramas (con y sin señal) se implementan y se prueban. Una lista de versiones de Codex verificadas, consultada como `CodexShellFeedbackVersionSupported` de HCD-076, elige la rama. Si la lista está vacía no se consulta la versión; si no lo está, la versión se obtiene una sola vez por conversación y se guarda en un marcador por conversación incluido en `perTurnStatePaths`, para no lanzar `codex --version` (hasta 500 ms) en cada prompt. Si la sonda no encuentra una fuente ligada al proceso, se acepta el riesgo de que `codex` del `PATH` del hook no sea el que corre; ante la duda (versión ilegible o error) actúa la rama sin señal: la rama con señal solo actúa en versiones verificadas por la sonda, y cualquier otra versión (o versión desconocida) usa la rama sin señal, donde FR-005 pasa a ser de mejor esfuerzo por palabras clave (Q5). Si la sonda no muestra señal en 0.167.0, la lista de versiones verificadas queda vacía. La sonda va en el primer slice y fija esa lista, no bloquea el resto del trabajo. La sonda usa también un `HOME` temporal para el servidor y los hooks de gomemory, de modo que nada se escribe en `~/.memory`, y busca en el payload o el entorno del hook una fuente de versión ligada al proceso de Codex. En la sonda el proyecto temporal tiene Octopus activo (`.memory/settings.json` del proyecto temporal) y gomemory registrado en el `config.toml` temporal, y el proveedor sintético emite llamadas con los nombres exactos `mcp__gomemory__get_context` y `mcp__gomemory__octopus_route_task`.
- En la rama sin señal: si la sonda muestra que Codex no lo envía, al inicio, tras compactar y en los prompts que pidan un plan por palabras clave, para seguir cumpliendo FR-005 de la feature 019 (Q4). Q4 sustituye el «solo inicio y compactación» de Q1; la «opción D» que Q1 dejaba como salida es esta detección por palabras clave.
- Regla de las palabras clave (rama sin señal): coincidencia de palabra completa, sin distinguir mayúsculas ni tildes, con `plan`, `planes`, `planear`, `planea`, `planeemos`, `planifica`, `planificar`, `planificación`, `planifiquemos`, `planning`, `enfoque`, `estrategia`, `approach`, `strategy` o un prompt que empiece por `/plan`. «explanation», «planta» o «planeta» no coinciden. Para no volver a acumular, tras emitirlo por palabra clave no se repite por palabra clave en los 10 prompts siguientes de la conversación. Solo una emisión por palabra clave abre esa ventana (la del primer prompt no); el contador vive en un marcador por conversación (`perConversationPath`, como `.plan-reminder-emitted`), se añade a `perTurnStatePaths` para que una conversación nueva lo reinicie, y la compactación también lo reinicia. La lista amplía la de Q4 con sus formas habituales y queda sujeta a la aprobación de la definición.
- Una sonda aislada con Codex 0.167.0 en sesión interactiva (TUI; `codex exec` no ejecuta hooks), con el arnés de `docs/evidence/hcd076/probe/` (proveedor Responses sintético en loopback, `CODEX_HOME` y proyecto temporales con su propio `config.toml`, sin tocar `~/.codex` ni usar credenciales reales), que registre el payload de `UserPromptSubmit` (en particular `permission_mode`) en modo Plan y en modo Default, cada uno con dos valores de `approval_policy` (`never` y `on-request`), y al menos una `McpToolCall` con `server: gomemory` que demuestre que los nombres `mcp__gomemory__…` se ejecutan, incluida una llamada a `octopus_route_task` pedida con el texto literal de la regla de Octopus. Evidencia en `docs/evidence/hcd077/`.
- Regla de decisión de la sonda: hay señal solo si `permission_mode` vale `"plan"` en modo Plan con las dos políticas y es distinto de `"plan"` en modo Default con las dos. Cualquier otro resultado (campo ausente, mismo valor en ambos modos, `"plan"` en Default) cuenta como sin señal, y en ese caso tanto `planEntryFromPrompt` como `claimPlanReminder` ignoran `permission_mode` cuando el agente es Codex, para no entregar el documento ni el recordatorio fuera de modo Plan. Si el arnés no consigue entrar en modo Plan desde la TUI, el resultado cuenta también como sin señal. La sonda demuestra que Codex resuelve y ejecuta los nombres `mcp__gomemory__…` (el proveedor sintético decide la llamada), no que el modelo obedezca el texto; para ello necesita un hook `UserPromptSubmit` propio que guarde el payload y una forma de cambiar de modo en `drive_tui.py`, que se documentan con la evidencia.
- El detalle del canal `turn_reminder` de Codex en `mem doctor` («recordatorio por turno activo», `activation_inspect.go`) describe la nueva política solo si el hook está migrado; con el hook antiguo sigue diciendo «por turno», porque es lo que ocurre. El de los demás agentes no cambia.
- Precisión de FR-005 y FR-006 (feature 019) y FR-008 (feature 035) en sus especificaciones, con referencia a esta unidad. FR-005 y SC-003 se anotan como de mejor esfuerzo por palabras clave en Codex sin señal (Q5): no cubren una entrada a plan sin palabra clave ni una petición dentro de la ventana de 10 prompts, y esos casos quedan cubiertos solo por la instrucción permanente del protocolo. Para cumplir SC-006, `mem doctor` declara esa degradación en el detalle del canal de Codex. En la misma edición se corrige la cita de FR-008 de la 035, que remite a «FR-003/FR-006» cuando FR-003 trata de solicitudes triviales.
- Medición antes/después con un script versionado en `docs/evidence/hcd077/`, con ajustes fijos: Octopus apagado, Socrática apagada, grafo de código activo, idioma por defecto, planificación atómica activa, sin `permission_mode` en el payload, diez prompts fijos sin ninguna palabra clave y la conversación con menos de 5 minutos, para que el aviso de guardado (`computeSaveNudge`) no salga en ninguna de las dos mediciones. El «antes» usa el comando actual (`mem hook user-prompt-submit --emit=json` con 2.63.0) y reproduce así la medición 4.1 de la memoria 2362; el «después» usa `--emit=json --agent codex`. Las cifras de HCD-076 (3 455, con `context_compression_level: max` y ajustes copiados) quedan como contexto y no como línea base de C-07.

Excluido: cambios en la salida de otros agentes o de otros hooks, y en el presupuesto de contexto. `post-compact` solo añade el borrado del marcador de palabras clave a los que ya borra.
- Falsos positivos de las palabras clave (por ejemplo «plan» o «approach» en una frase que no pide un plan): se aceptan; la ventana de 10 prompts los acota a 297 caracteres por ventana.
- Claude Code, OpenCode y agy: su salida de `user-prompt-submit` no cambia, ni el bootstrap ni el recordatorio. El test de contrato que comprueba que el bootstrap de Claude materializa todas las tools sigue en verde.
- Ampliar `codex_context_budget` a `user-prompt-submit` (descartado por la medición 4.1, memoria 2362).
- El nudge de guardado, la regla de Octopus en turnos posteriores y `expand prompt`: ya tienen debounce o emisión al cambiar, o no emiten nada.
- Las salidas MCP de terceros (`codegraph_explore`): siguen como límite documentado por HCD-076.
- La atribución a `"claude"` que hace `recordPlanEntryActivity` cuando la entrada a plan llega de otro agente: es un defecto de diagnóstico ajeno a los tokens; se anota para otra unidad.
- Deducir Codex sin `--agent codex` (Q3): un `config.toml` antiguo sigue recibiendo la salida de siempre hasta que `mem setup-mcp` lo migre. No se usan heurísticas de payload ni de entorno.
- OpenCode (Q2): la precisión de FR-006 y FR-008 se limita a Codex. OpenCode sigue recibiendo el recordatorio de modo plan en cada turno.

## ¿Qué pasa si no lo hacemos?
Cada sesión de Codex empieza con unos 1 000 caracteres de instrucciones escritas para otro host (el `ToolSearch` con su línea `select:`), dentro de un primer prompt de 3 455. El modelo puede gastar llamadas o turnos intentando un `ToolSearch` que no existe, o aprender a ignorar el protocolo. Además, cada turno suma 297 caracteres (unos 75 tokens) de recordatorio de plan que se quedan en el historial: unos 3 600 tokens en una sesión de 50 turnos, que se reenvían en cada petición.

## Alternativa más barata
Cambiar solo el texto del bootstrap y dejar el recordatorio de plan en cada turno, como en la opción A. Ahorra unos 1 000 caracteres una sola vez por sesión y evita instrucciones inejecutables, pero no frena lo que crece con cada turno. La persona eligió la opción B el 2026-12-04, después de la medición 4.1. Otra alternativa más barata es apagar el recordatorio con `atomic_plan_disabled`, pero eso apaga también el método de plan en todos los agentes. No se toma.

## Historias
### US1. Bootstrap ejecutable en Codex
Como persona que usa Codex con gomemory, quiero que el primer prompt solo traiga instrucciones que Codex puede ejecutar, para no pagar por un ToolSearch inexistente ni enseñar al modelo a ignorar el protocolo.
- C-01: Dado un proyecto con gomemory y el hook instalado con `--agent codex`, cuando Codex envía el primer prompt de la sesión, entonces el `additionalContext` pide `get_context()` y, para planificar, `get_plan_context()`, y no contiene `ToolSearch` ni `select:`, tanto con Octopus activo como apagado.
- C-02: Dado el mismo primer prompt en Claude Code (sin `--agent codex`), cuando se ejecuta el hook, entonces la salida es idéntica a la de antes del cambio y el test de contrato del bootstrap sigue en verde.
- C-03: Dado un `~/.codex/config.toml` con el hook `mem hook user-prompt-submit --emit=json` sin `--agent`, cuando se ejecuta `setup-mcp` dos veces, entonces el hook queda con `--agent codex`, conserva la ruta del binario, no se duplica, la primera ejecución avisa de que Codex pedirá autorizar de nuevo el hook y la segunda no cambia nada, y `mem doctor` lo reporta como instalado.
- C-08: Dado un `~/.codex/config.toml` con ese hook sin `--agent codex`, cuando se ejecuta `mem doctor`, entonces el canal de entrada a plan de Codex queda en `StateOutdated` con un detalle que nombra la falta de `--agent codex` y propone `mem setup-mcp --scope global --agents codex` (un hook con `--agent codex` o `--agent=codex` cuenta como migrado); y el hook, mientras tanto, entrega la misma salida que antes del cambio.

### US2. Recordatorio de plan sin acumulación en Codex
Como persona que usa Codex en sesiones largas, quiero que el recordatorio de modo plan llegue cuando sirve y no en cada turno, para que el historial no crezca con texto repetido.
- C-04: Dado Codex con la planificación atómica activa, cuando envía los turnos 2 a 10 sin `permission_mode: "plan"` y sin ninguna palabra clave de la regla del alcance (en cualquiera de las dos ramas), entonces el `additionalContext` de esos turnos contiene 0 caracteres del recordatorio de modo plan.
- C-05: Dado Codex tras una compactación (en cualquiera de las dos ramas), cuando se envía el siguiente prompt, entonces el agente recibe el bootstrap de Codex y el recordatorio de modo plan una vez; si ese prompt llega con `permission_mode: "plan"` en la rama con señal, recibe el documento de plan en lugar del recordatorio.
- C-11: Dada una versión de Codex dentro de la lista verificada (rama con señal) y un payload de Codex con `permission_mode: "plan"`, cuando se envía el prompt, entonces recibe el documento de plan de `planEntryFromPrompt` una vez por sesión y no el recordatorio en cada turno.
- C-12: Dada una versión fuera de la lista verificada (rama sin señal) y un payload de Codex (`--agent codex`) con `permission_mode: "plan"`, cuando se envía el prompt, entonces no recibe el documento de plan; y el mismo payload en Claude Code sí lo recibe como antes.
- C-10: Dada una versión fuera de la lista verificada (rama sin señal), cuando Codex envía en el turno 20 un prompt con una palabra clave de la regla del alcance, entonces recibe el recordatorio de modo plan en ese turno; un prompt con «explanation», «planta» o sin palabra clave no lo recibe; otro prompt con palabra clave dentro de los 10 siguientes (turnos 21 a 30) tampoco lo recibe, y uno con palabra clave en el turno 31 sí lo recibe.
- C-09: Dada la sonda interactiva aislada con Codex 0.167.0, cuando se envía un prompt en cada una de las 4 combinaciones de modo (Plan, Default) y `approval_policy` (`never`, `on-request`), entonces `docs/evidence/hcd077/` registra la versión, el modo, la política y el `permission_mode` observado en cada una, más una `McpToolCall` de gomemory y otra de `mcp__gomemory__octopus_route_task` que Codex resuelve y ejecuta, sin escribir nada en `~/.memory` ni en `~/.codex`; y la lista de versiones verificadas para la rama con señal es la que fija la regla de decisión del alcance.
- C-15: Dada una versión de Codex fuera de la lista verificada (o desconocida), cuando se envía un prompt con palabra clave, entonces actúa la rama sin señal y se recibe el recordatorio.
- C-13: Dado Codex con el hook migrado, cuando se ejecuta `mem doctor`, entonces el detalle del canal `turn_reminder` de Codex en ámbito de usuario (donde vive su hook; si Codex declara también ámbito de proyecto, el mismo texto) describe la nueva política, en la rama sin señal declara que la entrada a plan es de mejor esfuerzo por palabras clave, y no dice «recordatorio por turno»; con el hook sin migrar lo sigue diciendo; y el detalle de Claude Code, OpenCode y agy no cambia.
- C-14: Dadas `specs/019-deterministic-plan-trigger/spec.md` (FR-006) y `specs/035-hook-integrity-compression/spec.md` (FR-008), cuando se leen tras el cambio, entonces ambas precisan que Codex ya no recibe el recordatorio en cada turno y citan HCD-077, la de la 019 anota FR-005 y SC-003 como de mejor esfuerzo por palabras clave en Codex sin señal, con sus dos huecos, y la de la 035 ya no cita FR-003.
- C-06: Dado Claude Code (`user-prompt-submit` con dialecto `claude`), agy (dialecto `agy`) u OpenCode (`hookNudge`), cuando se envían los mismos turnos, entonces su recordatorio de plan sale en los mismos turnos que antes del cambio.

### US3. Medición antes y después
Como mantenedor, quiero el antes y el después medidos con el mismo arnés, para comprobar el ahorro y no suponerlo.
- C-07: Dado el script versionado en `docs/evidence/hcd077/` con proyecto y `HOME` temporales, cuando se mide con 2.63.0 y `--emit=json` (antes) y con el cambio y `--emit=json --agent codex` (después) el turno 1 y los turnos 2 a 10, entonces el informe registra los caracteres de `additionalContext` por turno (0 si la salida es `{}`) y el acumulado al turno 10 con los ajustes fijos del alcance, el bootstrap de Codex mide 350 caracteres como máximo, el turno 1 baja al menos (bootstrap «antes» medido − 350) caracteres, los turnos 2 a 10 bajan a 0 caracteres de recordatorio (9 × 297 = 2 673 menos), el aviso de guardado y la sección de Socrática no aparecen en ninguna de las dos mediciones (Socrática apagada en el script) y el acumulado al turno 10 baja al menos la suma de ambas reducciones.

## Aclaraciones
- [x] Q1. ¿En qué turnos debe recibir Codex el recordatorio de modo plan? → A: igual que Claude Code: al inicio de la conversación, tras compactar y cuando llegue permission_mode "plan"; si la sonda muestra que Codex no lo envía, solo inicio y compactación (D queda como salida sin rehacer la unidad)
- [x] Q2. ¿La precisión de FR-006 (019) y FR-008 (035) se limita a Codex o se extiende también a OpenCode? → A: solo Codex; OpenCode sigue con el recordatorio en cada turno y queda fuera del alcance
- [x] Q3. ¿Qué recibe un config.toml antiguo con el hook user-prompt-submit sin --agent codex hasta que se vuelva a ejecutar setup-mcp? → B: el hook antiguo sigue recibiendo la salida de siempre hasta que mem setup-mcp lo migre a --agent codex, y mem doctor lo marca como desactualizado con el comando que lo arregla (si doctor ya compara el comando completo, basta un test que lo demuestre)
- [x] Q4. Si la sonda sale sin señal, ¿cómo se cumple FR-005 de la 019 (método disponible al entrar en plan en cualquier punto de la sesión) en Codex? → A: si la sonda sale sin señal, el recordatorio de modo plan también sale en los prompts que pidan un plan por palabras clave (plan, enfoque, estrategia, /plan), además del inicio y la compactación
- [x] Q5. En Codex sin señal, ¿FR-005 de la 019 pasa a ser explícitamente de mejor esfuerzo por palabras clave (y se anota así en la spec), o se exige además otra cobertura? → A: en Codex sin señal FR-005 pasa a ser explícitamente de mejor esfuerzo por palabras clave y se anota así en la spec de la 019; los huecos los cubre la instrucción permanente del protocolo

## Slices
### VS-01. Línea base reproducible del «antes»
Tareas: 1
Criterios: C-07

Script versionado en `docs/evidence/hcd077/` con proyecto y `HOME` temporales y los ajustes fijos del alcance; mide con 2.63.0 y `--emit=json` el turno 1 (con el desglose del bootstrap) y los turnos 2 a 10. Va antes de tocar código para que el «antes» no dependa del cambio, y fija el umbral del turno 1 de C-07. C-07 se cierra en VS-05.

### VS-02. Sonda de `permission_mode` en Codex 0.167.0
Tareas: 2, 3
Criterios: C-09

Arnés aislado (`CODEX_HOME` y `HOME` temporales, proveedor sintético) con hook `UserPromptSubmit` que guarda el payload y cambio de modo en la TUI; las 4 combinaciones de modo y política, más las `McpToolCall` de gomemory. Su resultado fija la lista de versiones verificadas que usa VS-04; no bloquea VS-03.

### VS-03. Bootstrap ejecutable en Codex y migración del hook
Tareas: 4, 5, 6
Criterios: C-01, C-02, C-03, C-08

Con `--agent codex`, el primer prompt lleva el bootstrap de Codex (sin `ToolSearch` ni `select:`); sin él, todo igual. `setup-mcp` migra el hook con aviso de reautorización y `mem doctor` marca el hook antiguo como `StateOutdated`.

### VS-04. Recordatorio de plan sin acumulación en Codex
Tareas: 7, 8, 9, 10, 11, 12
Criterios: C-04, C-05, C-06, C-10, C-11, C-12, C-13, C-14, C-15

Elección de rama por lista de versiones verificadas; rama con señal igual que Claude; rama sin señal con palabras clave, ventana de 10 prompts e `permission_mode` ignorado; `turn_reminder` de `mem doctor` y especificaciones 019 y 035 actualizados; Claude Code, OpenCode y agy sin cambios.

### VS-05. Medición del «después»
Tareas: 13, 14
Criterios: C-07

Mismo script de VS-01 con `--emit=json --agent codex`; informe antes/después con los umbrales de C-07.

## Checklist

Las tareas 1, 3 y 13 son mediciones u observaciones reales y no tienen rojo: se registran con `--manual`. La tarea 1 va antes de cualquier cambio de código. La tarea 7 depende del resultado de la 3. La tarea 14 va al final.

- [x] 1. Medir el «antes» con un script versionado → evidencia manual en `docs/evidence/hcd077/measure.sh` y `docs/evidence/hcd077/before.md`: con 2.63.0, `--emit=json`, proyecto y `HOME` temporales y los ajustes fijos del alcance, caracteres de `additionalContext` del turno 1 (con el desglose del bootstrap) y de los turnos 2 a 10, acumulado al turno 10 y umbral derivado del turno 1 para C-07.
- [x] 2. Preparar el arnés de la sonda de `permission_mode` → `bash docs/evidence/hcd077/probe/selftest.sh` (el hook `UserPromptSubmit` del arnés guarda el payload en un archivo, `drive_tui.py` acepta la secuencia de cambio de modo, y `CODEX_HOME` y `HOME` apuntan a directorios temporales distintos de `~/.codex` y `~/.memory`).
- [x] 3. Ejecutar la sonda en Codex 0.167.0 → evidencia manual en `docs/evidence/hcd077/codex-0.167.0.md`: `permission_mode` observado en las 4 combinaciones de modo (Plan, Default) y `approval_policy` (`never`, `on-request`), fuente de versión ligada al proceso si existe, `McpToolCall` de `mcp__gomemory__get_context` y `mcp__gomemory__octopus_route_task`, sin escrituras en `~/.memory` ni `~/.codex`, y la conclusión de la regla de decisión (con o sin señal).
- [x] 4. Añadir el bootstrap de Codex y elegirlo solo con `--agent codex` en `hookUserPromptSubmit` → `go test ./adapters/primary/cli -run '^TestHCD077CodexBootstrap$' -count=1` (con `--agent codex` pide `get_context()` y `get_plan_context()`, sin `ToolSearch` ni `select:`, 350 caracteres como máximo con Octopus apagado, y con Octopus activo incluye su regla; sin `--agent codex` la salida es idéntica a la actual y el test de contrato del bootstrap sigue en verde).
- [x] 5. Instalar y migrar el hook `UserPromptSubmit` de Codex con `--agent codex` en `setup-mcp` → `go test ./adapters/primary/cli -run '^TestHCD077CodexPromptHookAgent$' -count=1` (migra el hook sin `--agent`, conserva la ruta del binario, no duplica, avisa de la reautorización en la primera ejecución y la segunda no cambia nada).
- [x] 6. Marcar en `mem doctor` el hook de Codex sin `--agent codex` como `StateOutdated` → `go test ./adapters/primary/setup -run '^TestHCD077CodexPlanEntryOutdated$' -count=1` (presente sin `--agent` → `StateOutdated` con detalle y remedio `mem setup-mcp --scope global --agents codex`; `--agent codex` y `--agent=codex` → OK; ausente → `StateMissing`).
- [x] 7. Añadir la lista de versiones de Codex con señal de plan y su consulta cacheada por conversación, con el valor que fijó la tarea 3 → `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (versión verificada → rama con señal; otra, desconocida o ilegible → sin señal; lista vacía no lanza `codex --version`; el marcador de versión está en `perTurnStatePaths`).
- [x] 8. Aplicar en Codex la rama con señal igual que en Claude y el reinicio tras compactar en ambas ramas → `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderWithSignal$' -count=1` (turnos 2 a 10 sin señal ni palabra clave: 0 caracteres de recordatorio; `permission_mode: "plan"`: documento de plan una vez y recordatorio una vez en la reentrada; tras compactar: bootstrap de Codex y recordatorio una vez, o documento si llega en modo plan).
- [x] 9. Aplicar en Codex la rama sin señal con palabras clave y ventana de 10 prompts → `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderKeywords$' -count=1` (palabra clave en el turno 20 → recordatorio; «explanation», «planta» o sin palabra → nada; turnos 21 a 30 con palabra → nada; turno 31 → recordatorio; `permission_mode: "plan"` no entrega documento ni recordatorio; compactación y conversación nueva reinician la ventana).
- [x] 10. Ajustar el detalle del canal `turn_reminder` de Codex en `mem doctor` → `go test ./adapters/primary/setup -run '^TestHCD077CodexTurnReminderDetail$' -count=1` (hook migrado: describe la política nueva y, sin señal, declara la entrada a plan de mejor esfuerzo por palabras clave; hook sin migrar: «por turno»; Claude Code, OpenCode y agy sin cambios).
- [x] 11. Precisar FR-005, FR-006 y SC-003 de la feature 019 y FR-008 de la 035 → `grep -q 'HCD-077' specs/019-deterministic-plan-trigger/spec.md && grep -q 'HCD-077' specs/035-hook-integrity-compression/spec.md && ! grep -q 'FR-003/FR-006' specs/035-hook-integrity-compression/spec.md`.
- [x] 12. Conservar la salida de Claude Code, agy y OpenCode → `go test ./adapters/primary/cli -run '^TestHCD077OtherAgentsUnchanged$' -count=1` (mismos turnos con dialecto `claude`, `agy` y `hookNudge`: recordatorio y bootstrap idénticos a los de antes del cambio).
- [x] 13. Medir el «después» con el mismo script → evidencia manual en `docs/evidence/hcd077/after.md`: cifras antes y después con `--emit=json --agent codex`, comprobación de cada umbral de C-07 y conclusión; si algún umbral no se cumple, no se afirma la mejora.
- [x] 14. Ejecutar la regresión completa → `go vet ./... && go test ./...`.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-04 18:27 -05:00 · tarea 1 · manual · caducada
      Medición del antes con docs/evidence/hcd077/measure.sh y mem 2.63.0 instalado (--emit=json), proyecto y HOME temporales con los ajustes fijos: turno 1 = 3455 caracteres (bootstrap 1303, línea select: 1001, contiene ToolSearch), turnos 2-10 = 297 cada uno (recordatorio de plan), acumulado al turno 10 = 6128. Umbrales C-07: turno 1 baja >= 953 y acumulado baja >= 3626. Registrado en docs/evidence/hcd077/before.md.
- 2026-12-04 18:28 -05:00 · tarea 2 · verde · caducada · `bash docs/evidence/hcd077/probe/selftest.sh` (salida 0)
      selftest ok
- 2026-12-04 18:36 -05:00 · tarea 3 · manual · caducada
      Sonda aislada Codex 0.167.0 (CODEX_HOME y HOME temporales, proveedor sintético): permission_mode = bypassPermissions con approval_policy never y default con on-request, tanto en Default como en Plan (/plan; Codex sí comunica Plan Mode al modelo). Nunca vale plan: sin señal, lista de versiones verificadas vacía. Payload sin campo de versión. McpToolCall completadas: mcp__gomemory__get_context y mcp__gomemory__octopus_route_task (namespace mcp__gomemory). ~/.memory intacto; el único cambio en ~/.codex (logs_2.sqlite-wal) es de la app de escritorio abierta. Evidencia en docs/evidence/hcd077/codex-0.167.0.md.
- 2026-12-04 18:37 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexBootstrap$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd077_bootstrap_test.go:25:11: undefined: firstPromptBootstrap
      adapters/primary/cli/hcd077_bootstrap_test.go:41:33: undefined: firstPromptBootstrap
      adapters/primary/cli/hcd077_bootstrap_test.go:49:14: undefined: firstPromptBootstrap
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-04 18:37 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexBootstrap$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.491s
- 2026-12-04 18:37 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPromptHookAgent$' -count=1` (salida 1)
      --- FAIL: TestHCD077CodexPromptHookAgent (0.00s)
          hcd077_codex_hooks_test.go:23: comando canónico = "mem hook user-prompt-submit --emit=json"
      FAIL
      FAIL	mem/adapters/primary/cli	0.345s
      FAIL
- 2026-12-04 18:38 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPromptHookAgent$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.416s
- 2026-12-04 18:38 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestHCD077CodexPlanEntryOutdated$' -count=1` (salida 1)
      --- FAIL: TestHCD077CodexPlanEntryOutdated (0.00s)
          --- FAIL: TestHCD077CodexPlanEntryOutdated/sin_--agent (0.00s)
              hcd077_plan_entry_test.go:43: estado missing, want outdated ("falta el hook UserPromptSubmit (mem hook user-prompt-submit) en ~/.codex/config.toml")
          --- FAIL: TestHCD077CodexPlanEntryOutdated/con_--agent=codex (0.00s)
              hcd077_plan_entry_test.go:43: estado missing, want ok ("falta el hook UserPromptSubmit (mem hook user-prompt-submit) en ~/.codex/config.toml")
      FAIL
      FAIL	mem/adapters/primary/setup	0.250s
      FAIL
- 2026-12-04 18:38 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD077CodexPlanEntryOutdated$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.244s
- 2026-12-04 18:39 -05:00 · tarea 7 · rojo observado · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd077_plan_signal_test.go:16:12: undefined: setup.CodexPlanSignalVersionSupported
      adapters/primary/cli/hcd077_plan_signal_test.go:20:11: undefined: setup.CodexPlanSignalAny
      adapters/primary/cli/hcd077_plan_signal_test.go:29:5: undefined: codexPlanSignal
      adapters/primary/cli/hcd077_plan_signal_test.go:39:6: undefined: codexPlanSignal
      adapters/primary/cli/hcd077_plan_signal_test.go:45:16: undefined: codexVersionMarkerPath
      adapters/primary/cli/hcd077_plan_signal_test.go:47:5: undefined: codexPlanSignal
      adapters/primary/cli/hcd077_plan_signal_test.go:50:16: undefined: codexVersionMarkerPath
      adapters/primary/cli/hcd077_plan_signal_test.go:52:5: undefined: codexPlanSignal
      adapters/primary/cli/hcd077_plan_signal_test.go:56:56: undefined: codexVersionMarkerPath
      adapters/primary/cli/hcd077_plan_signal_test.go:65:64: undefined: codexPlanSignalSupported
      adapters/primary/cli/hcd077_plan_signal_test.go:65:64: too many errors
      ok  	mem/adapters/primary/setup	0.206s [no tests to run]
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-04 18:39 -05:00 · tarea 7 · falló · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/codex_plan_signal.go:17:2: codexInstalledVersion redeclared in this block
      	adapters/primary/cli/cmd_doctor_compression.go:17:5: other declaration of codexInstalledVersion
      ok  	mem/adapters/primary/setup	0.246s [no tests to run]
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-04 18:39 -05:00 · tarea 7 · falló · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (salida 1)
      ok  	mem/adapters/primary/setup	0.201s [no tests to run]
      --- FAIL: TestHCD077CodexPlanSignalVersion (0.00s)
          hcd077_plan_signal_test.go:43: la versión debe consultarse una vez por conversación, no 2
      FAIL
      FAIL	mem/adapters/primary/cli	0.356s
      FAIL
- 2026-12-04 18:39 -05:00 · tarea 7 · falló · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (salida 1)
      goroutine 36 [running]:
      testing.tRunner.func1.2({0x1061c1748, 0x106352010})
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/testing/testing.go:2125 +0x1a0
      testing.tRunner.func1()
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/testing/testing.go:2128 +0x2c8
      panic({0x1061c1748?, 0x106352010?})
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/runtime/panic.go:859 +0x120
      mem/adapters/primary/cli.nudgeStatePath(0x38ac144b07e0?, {0x38ac144b07e0, 0x5f})
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/nudge.go:55 +0x24
      mem/adapters/primary/cli.perTurnStatePaths(0x38ac14465bb8, {0x38ac144b07e0, 0x5f})
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/conversation.go:114 +0x6c
      mem/adapters/primary/cli.TestHCD077CodexPlanSignalVersion(0x38ac1445d8c8)
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/hcd077_plan_signal_test.go:56 +0x4e4
      testing.tRunner(0x38ac1445d8c8, 0x106282b60)
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/testing/testing.go:2195 +0xc4
      created by testing.(*T).Run in goroutine 1
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/testing/testing.go:2260 +0x3b8
      FAIL	mem/adapters/primary/cli	0.377s
      FAIL
- 2026-12-04 18:39 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.196s [no tests to run]
      ok  	mem/adapters/primary/cli	0.367s
- 2026-12-04 18:40 -05:00 · tarea 8 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderWithSignal$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd077_plan_reminder_test.go:45:7: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:57:12: undefined: planEntryPayloadFor
      adapters/primary/cli/hcd077_plan_reminder_test.go:60:6: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:63:5: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:68:11: undefined: postCompactPlanMarkers
      adapters/primary/cli/hcd077_plan_reminder_test.go:69:128: undefined: planKeywordWindowPath
      adapters/primary/cli/hcd077_plan_reminder_test.go:77:6: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:83:6: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:97:10: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:107:7: undefined: codexPlanKeyword
      adapters/primary/cli/hcd077_plan_reminder_test.go:107:7: too many errors
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-04 18:40 -05:00 · tarea 9 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderKeywords$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd077_plan_reminder_test.go:45:7: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:57:12: undefined: planEntryPayloadFor
      adapters/primary/cli/hcd077_plan_reminder_test.go:60:6: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:63:5: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:68:11: undefined: postCompactPlanMarkers
      adapters/primary/cli/hcd077_plan_reminder_test.go:69:128: undefined: planKeywordWindowPath
      adapters/primary/cli/hcd077_plan_reminder_test.go:77:6: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:83:6: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:97:10: undefined: subsequentPlanReminder
      adapters/primary/cli/hcd077_plan_reminder_test.go:107:7: undefined: codexPlanKeyword
      adapters/primary/cli/hcd077_plan_reminder_test.go:107:7: too many errors
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-04 18:41 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderWithSignal$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.446s
- 2026-12-04 18:41 -05:00 · tarea 9 · falló · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderKeywords$' -count=1` (salida 1)
      --- FAIL: TestHCD077CodexPlanReminderKeywords (0.06s)
          hcd077_plan_reminder_test.go:140: precondición: abrir la ventana
      FAIL
      FAIL	mem/adapters/primary/cli	0.331s
      FAIL
- 2026-12-04 18:41 -05:00 · tarea 9 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderKeywords$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.371s
- 2026-12-04 18:41 -05:00 · tarea 10 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestHCD077CodexTurnReminderDetail$' -count=1` (salida 1)
      --- FAIL: TestHCD077CodexTurnReminderDetail (0.35s)
          hcd077_turn_reminder_test.go:40: con el hook migrado, Codex no debe decir «por turno»: "recordatorio por turno activo"
          hcd077_turn_reminder_test.go:44: el detalle de Codex debe nombrar "palabras clave": "recordatorio por turno activo"
          hcd077_turn_reminder_test.go:44: el detalle de Codex debe nombrar "mejor esfuerzo": "recordatorio por turno activo"
      FAIL
      FAIL	mem/adapters/primary/setup	0.573s
      FAIL
- 2026-12-04 18:42 -05:00 · tarea 10 · verde · caducada · `go test ./adapters/primary/setup -run '^TestHCD077CodexTurnReminderDetail$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.340s
- 2026-12-04 18:42 -05:00 · tarea 11 · rojo observado · caducada · `grep -q 'HCD-077' specs/019-deterministic-plan-trigger/spec.md && grep -q 'HCD-077' specs/035-hook-integrity-compression/spec.md && ! grep -q 'FR-003/FR-006' specs/035-hook-integrity-compression/spec.md` (salida 1)
- 2026-12-04 18:42 -05:00 · tarea 11 · verde · caducada · `grep -q 'HCD-077' specs/019-deterministic-plan-trigger/spec.md && grep -q 'HCD-077' specs/035-hook-integrity-compression/spec.md && ! grep -q 'FR-003/FR-006' specs/035-hook-integrity-compression/spec.md` (salida 0)
- 2026-12-04 18:42 -05:00 · tarea 12 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD077OtherAgentsUnchanged$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.297s
- 2026-12-04 18:43 -05:00 · tarea 13 · manual · vigente
      Medición del después con docs/evidence/hcd077/measure.sh y el binario del árbol (--emit=json --agent codex): turno 1 = 2375 (antes 3455, baja 1080 >= 953), bootstrap 223 <= 350 sin ToolSearch ni select:, turnos 2-10 = 0 (antes 297), acumulado 2375 (antes 6128, baja 3753 >= 3626). Sin --agent codex el mismo binario da 6128, idéntico al antes. Sin aviso de guardado ni Socrática. Todos los umbrales de C-07 se cumplen. Registrado en docs/evidence/hcd077/after.md.
- 2026-12-04 18:43 -05:00 · tarea 14 · verde · vigente · `go vet ./... && go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	(cached)
      ok  	mem/adapters/secondary/persistence	27.644s
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	31.712s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	0.887s
      ok  	mem/tests/contract	85.094s
      ok  	mem/tests/integration	40.368s
      ?   	mem/version	[no test files]
- 2026-12-04 18:44 -05:00 · tarea 1 · manual · vigente
      Reobservado sobre el código final: docs/evidence/hcd077/measure.sh con el mem 2.63.0 instalado y --emit=json vuelve a dar acumulado 6128 al turno 10 y bootstrap 1303 (ToolSearch, select: 1001), igual que before.md.
- 2026-12-04 18:45 -05:00 · tarea 3 · manual · vigente
      Reobservado sobre el arnés final: sonda TUI con approval_policy on-request y /plan; Codex comunica Plan Mode al modelo (collaboration_plan=true) y el hook UserPromptSubmit recibe permission_mode=default, no plan. Se mantiene la conclusión de codex-0.167.0.md: sin señal, lista de versiones vacía.
- 2026-12-04 18:46 -05:00 · tarea 2 · verde · vigente · `bash docs/evidence/hcd077/probe/selftest.sh` (salida 0)
      selftest ok
- 2026-12-04 18:46 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD077CodexBootstrap$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	1.089s
- 2026-12-04 18:46 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD077CodexPromptHookAgent$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.476s
- 2026-12-04 18:46 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/setup -run '^TestHCD077CodexPlanEntryOutdated$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.436s
- 2026-12-04 18:46 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD077CodexPlanSignalVersion$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.291s [no tests to run]
      ok  	mem/adapters/primary/cli	0.341s
- 2026-12-04 18:46 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderWithSignal$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.420s
- 2026-12-04 18:46 -05:00 · tarea 9 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD077CodexPlanReminderKeywords$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.426s
- 2026-12-04 18:46 -05:00 · tarea 10 · verde · vigente · `go test ./adapters/primary/setup -run '^TestHCD077CodexTurnReminderDetail$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.633s
- 2026-12-04 18:46 -05:00 · tarea 11 · verde · vigente · `grep -q 'HCD-077' specs/019-deterministic-plan-trigger/spec.md && grep -q 'HCD-077' specs/035-hook-integrity-compression/spec.md && ! grep -q 'FR-003/FR-006' specs/035-hook-integrity-compression/spec.md` (salida 0)
- 2026-12-04 18:46 -05:00 · tarea 12 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD077OtherAgentsUnchanged$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.381s

## Siguiente
Cerrada con aprobación sobre la revisión 822b2209fbb5.
