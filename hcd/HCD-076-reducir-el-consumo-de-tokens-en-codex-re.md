# Reducir el consumo de tokens en Codex reutilizando la compresión existente

ID: HCD-076
Tipo: technical
Carril: full
Motivo: Decisiones interdependientes: contrato del hook shell en Codex 0.167.0, presupuesto del bloque de arranque solo para Codex y límite aceptado para salidas MCP ajenas

## Intención
Que Codex reciba menos tokens por turno de las salidas que hoy no pasan por la compresión de gomemory (salidas de Bash no excluidas y bloque de arranque), con medición antes y después y sin dependencias nuevas


## Alcance
Incluido: medir en un proyecto temporal el bloque de arranque que Codex recibe (`mem hook session-start` y `mem hook user-prompt-submit`) y una salida de Bash voluminosa no excluida; repetir con Codex 0.167.0 la sonda interactiva aislada de HCD-014 (tarea 2) para el dialecto `codex-shell`; ampliar `CodexShellFeedbackVersionSupported` solo si esa sonda observa la sustitución; dejar el hook registrado de forma coherente con el resultado y que `doctor` indique cómo activar `tool_output_compression` cuando la versión esté verificada, sin activarlo automáticamente porque afecta también a Claude Code y OpenCode; reducir el bloque de arranque de Codex con el ajuste `codex_context_budget` en settings del proyecto (Q1, Q3); informar en `doctor` que las salidas MCP ajenas no se comprimen en Codex (Q2); medir de nuevo y registrar la diferencia.
Excluido: tokenizador y tokens de razonamiento del modelo; reescritura de salidas MCP ajenas (`codegraph_explore`), que queda como límite documentado (Q2); compresión de lecturas exactas (`cat`, `sed -n` y afines), que HCD-014 excluyó a propósito; la métrica de contexto de pi-gomemory, que se comprobó correcta (último turno, sin doble conteo de caché); proxies o redirección de tráfico real; dependencias nuevas; versiones de Codex distintas de la instalada y probada.

## ¿Qué pasa si no lo hacemos?
Con Codex 0.167.0 el hook `codex-shell` no se registra ni actúa: la guarda de HCD-014 solo admite `codex-cli 0.166.0`, y `tool_output_compression` es un ajuste por proyecto que solo algunos proyectos tienen activado. Toda salida de Bash llega entera al modelo en cada turno en que permanece en el historial. El bloque de arranque se entrega igual que en agentes con ventana mayor, sin medición de cuánto ocupa en Codex. `get_context` y las respuestas de gomemory ya se comprimen en el servidor con nivel `max`, así que el problema no está ahí.

## Alternativa más barata
Activar `tool_output_compression` y añadir `codex-cli 0.167.0` a la lista sin repetir la sonda. Se descarta: HCD-014 exige comprobar el contrato del host en cada versión (`CodexShellFeedbackVersionSupported` lo documenta), y un hook ignorado o rechazado no ahorra nada y puede marcar herramientas como fallidas. La alternativa de solo medir y documentar el límite es viable si la sonda de 0.167.0 falla.

## Base comprobada
- 2026-12-03: `codex --version` = `codex-cli 0.167.0`; `~/.codex/config.toml` tiene hooks de ciclo y `expand`, sin `tool-output codex-shell`; `~/.memory/settings.json` (ajustes del proyecto con raíz en HOME; gomemory no tiene ajustes globales, memoria 719) tiene `context_compression_level: max` y no tiene `tool_output_compression`.
- `compressDeliveredContext` comprime `get_context`, `search_memories` y el arranque en el servidor con nivel `max`, sea cual sea el host.
- `rewriteToolOutput` no emite nada para el runtime `codex` (Codex rechaza `updatedMCPToolOutput`) y excluye `codegraph_explore` y lecturas exactas.
- Antecedente: HCD-014 (tareas 2, 10 y 25) probó el dialecto en 0.166.0 con PTY, configuración temporal y proveedor sintético en loopback.
- Normas: Constitución §3 (capas), §10 (pruebas deterministas, sin red pública) y Playbook HCD-EVIDENCE-01 y HCD-TDD-01.

## Historias
### US1. Salidas de Bash comprimidas en Codex
Como persona que trabaja con Codex, quiero que las salidas de Bash voluminosas lleguen reducidas y recuperables, para no pagar su tamaño completo en cada turno.
- C-01: Dado Codex 0.167.0 con la sonda interactiva aislada superada, cuando una orden Bash no excluida produce una salida por encima de `ToolOutputMinTokens`, entonces el siguiente `function_call_output` que recibe el proveedor contiene la versión reducida con referencia recuperable y no el original.
- C-02: Dado que la sonda de 0.167.0 no observa la sustitución, cuando se ejecuten la instalación y el hook, entonces no se registra ni actúa para esa versión, `doctor` lo informa como no verificado y el límite queda documentado.
- C-08: Dada una versión de Codex verificada y `tool_output_compression` desactivado, cuando se ejecuta `mem setup-mcp` o `doctor`, entonces el ajuste no cambia y `doctor` indica cómo activarlo explícitamente.
- C-03: Dada una lectura exacta o una salida por debajo del umbral, cuando pasa por el hook, entonces llega intacta.

### US2. Bloque de arranque medido y acotado en Codex
Como persona que usa Codex, quiero conocer y limitar lo que el arranque inyecta, para que el bloque fijo no ocupe más ventana de la necesaria.
- C-04: Dado un proyecto temporal, cuando se ejecutan los hooks de arranque y de prompt de Codex, entonces se registran sus caracteres y su suma no supera `HookInlineContextMaxChars`.
- C-05: Dado `codex_context_budget` fijado en settings del proyecto, cuando arranca una sesión de Codex, entonces el bloque respeta ese presupuesto sin cambiar lo que reciben los demás agentes; sin el ajuste, el arranque no cambia.
- C-07: Dado Codex detectado, cuando se consulta `doctor`, entonces informa que las salidas MCP ajenas como `codegraph_explore` llegan sin comprimir porque el host no admite reescribirlas.

### US3. Ahorro medido
Como persona que mantiene gomemory, quiero cifras antes y después, para no confundir configuración con ahorro.
- C-06: Dado el mismo payload de prueba, cuando se mide antes y después del cambio, entonces se registran los caracteres entregados en cada caso y la diferencia; sin ahorro observado no se afirma mejora.


## Aclaraciones
- [x] Q1. ¿Cómo se fija el presupuesto del bloque de arranque solo para Codex? A) Ajuste codex_context_budget en settings, por proyecto y global (recomendada: sigue el mecanismo de configuración existente, es visible en doctor y reversible). B) Variable de entorno MEM_CODEX_CONTEXT_BUDGET en el comando del hook que escribe mem setup-mcp. C) No reducirlo: solo medirlo y documentar la cifra. → A, con el ajuste en settings: codex_context_budget por proyecto y global
- [x] Q2. ¿Qué se hace con las salidas MCP ajenas (codegraph_explore) que Codex no permite reescribir? A) Aceptarlo como límite documentado en esta unidad y en doctor (recomendada: no hay mecanismo del host y codegraph es otro repositorio). B) Abrir trabajo aparte en codegraph para que reduzca su propia salida, fuera de esta unidad. → A, documentado como límite en esta unidad y en doctor
- [x] Q3. Q1 pedía codex_context_budget por proyecto y global, pero gomemory no tiene ajustes globales: ReadSettings solo lee <raíz>/.memory/settings.json y ~/.memory/settings.json es el del proyecto HOME. ¿Cómo seguimos? A) Solo por proyecto, como el resto de ajustes (recomendada: usa el mecanismo existente sin crear uno nuevo). B) Crear una capa global nueva solo para este ajuste (por ejemplo en el directorio de datos de gomemory), con prevalencia del proyecto. C) Crear una capa global para todos los ajustes (cambio mayor, fuera de esta unidad). → A: solo por proyecto, como el resto de ajustes

## Slices
### VS-01. Línea base medida del arranque y de Bash en Codex
Tareas: 1, 2
Criterios: C-04

Entrega cifras reproducibles en un proyecto temporal: caracteres de `session-start` y `user-prompt-submit` frente a `HookInlineContextMaxChars`, y caracteres de una salida de Bash no excluida tal como llega hoy. Habilita la comparación de VS-05 y orienta el presupuesto de VS-03.

### VS-02. Hook `codex-shell` verificado en Codex 0.167.0 o descartado
Tareas: 3, 4, 5, 6, 7
Criterios: C-01, C-02, C-03, C-08

Repite la sonda interactiva aislada de HCD-014 en 0.167.0. Según lo observado, amplía la versión admitida y el registro del hook, o deja la versión sin admitir con `doctor` en no verificado. En ambos casos `tool_output_compression` no se activa solo y `doctor` indica cómo hacerlo cuando procede.

### VS-03. Presupuesto opcional del arranque para Codex
Tareas: 8, 9, 10
Criterios: C-05

Añade `codex_context_budget` en settings del proyecto y lo aplica solo al arranque de Codex; sin el ajuste y en los demás agentes la salida no cambia.

### VS-04. Límite MCP visible en `doctor`
Tareas: 11
Criterios: C-07

`doctor` informa, con Codex detectado, que las salidas MCP ajenas como `codegraph_explore` llegan sin comprimir.

### VS-05. Ahorro medido y regresión
Tareas: 12, 13
Criterios: C-06, C-04

Repite las mediciones de VS-01 con el mismo payload, registra la diferencia sin afirmar mejora si no la hay, y ejecuta la regresión completa.

## Checklist

Las tareas 1, 2, 3 y 12 son observaciones reales y no tienen rojo: se registran con `--manual`. La tarea 4 depende del resultado de la 3. La tarea 13 va al final.

- [x] 1. Medir la línea base del arranque de Codex en un proyecto temporal → evidencia manual en `docs/evidence/hcd076/baseline.md`: caracteres de `mem hook session-start` y `mem hook user-prompt-submit` con un payload sintético de Codex, su suma frente a `HookInlineContextMaxChars` y versión de `mem` y `codex`.
- [x] 2. Medir la línea base de una salida de Bash no excluida en Codex → evidencia manual en `docs/evidence/hcd076/baseline.md`: caracteres de un payload sintético por encima de `ToolOutputMinTokens` tras `mem hook tool-output codex-shell` con `tool_output_compression` activado solo en el proyecto temporal (salida vacía esperada con 0.167.0).
- [x] 3. Repetir con Codex 0.167.0 la sonda interactiva aislada de HCD-014 (tarea 2) para el dialecto `codex-shell` → evidencia manual en `docs/evidence/hcd076/codex-0.167.0.md`: PTY, configuración y proyecto temporales, proveedor Responses sintético en loopback; se observa o no que el siguiente `function_call_output` lleva la versión reducida en lugar del original.
- [x] 4. Ajustar `CodexShellFeedbackVersionSupported` al resultado de la tarea 3 → `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD076CodexShellVersionMatchesProbe$' -count=1` (0.167.0 admitida solo si la sonda observó la sustitución; 0.166.0 se conserva; versión desconocida o ausente rechazadas).
- [x] 5. Informar en `doctor` el estado del hook `codex-shell` para la versión instalada → `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexShellStatus$' -count=1` (verificado con versión admitida; no verificado y sin registro con versión no admitida).
- [x] 6. Mantener `tool_output_compression` como activación explícita con indicación de `doctor` → `go test ./adapters/primary/cli -run '^TestHCD076ToolOutputCompressionExplicit$' -count=1` (`mem setup-mcp` y `doctor` no cambian el ajuste; `doctor` indica el comando con versión verificada).
- [x] 7. Conservar intactas en `codex-shell` las lecturas exactas y las salidas por debajo del umbral → `go test ./adapters/primary/cli -run '^TestHCD076CodexShellKeepsSmallAndExactReads$' -count=1`.
- [x] 8. Añadir `codex_context_budget` a settings del proyecto → `go test ./adapters/secondary/persistence -run '^TestHCD076CodexContextBudgetSettings$' -count=1` (ausente, valor positivo y conservación tras otra escritura de settings).
- [x] 9. Aplicar `codex_context_budget` solo al arranque identificado como Codex → `go test ./adapters/primary/cli -run '^TestHCD076SessionStartCodexBudget$' -count=1` (con ajuste respeta el presupuesto; sin ajuste y para otros agentes la salida es idéntica a la actual).
- [x] 10. Identificar el arranque de Codex escribiendo `--agent codex` en su hook `session-start` desde `mem setup-mcp` → `go test ./adapters/primary/cli -run '^TestHCD076CodexSessionStartHookAgent$' -count=1` (idempotente, migra la entrada existente y conserva hooks ajenos).
- [x] 11. Informar en `doctor` que las salidas MCP ajenas no se comprimen en Codex → `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexMCPLimit$' -count=1` (aviso con Codex detectado; ausente sin Codex).
- [x] 12. Medir de nuevo con los mismos payloads y registrar la diferencia → evidencia manual en `docs/evidence/hcd076/after.md`: cifras antes y después de las tareas 1 y 2, diferencia y conclusión; sin reducción observada no se afirma mejora.
- [x] 13. Ejecutar la regresión completa → `go vet ./... && go test ./...`.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-03 21:40 -05:00 · tarea 1 · manual · caducada
      Línea base en proyecto temporal (HOME temporal con settings global copiado, compresión max), gomemory 2.62.2 y codex-cli 0.167.0, payloads sintéticos de Codex: session-start 2235 caracteres, user-prompt-submit 3455, suma 5690 frente al tope 10000. Cota inferior: mem context de solo lectura mide 23060 (pi-gomemory) y 11545 (gomemory), ambos por encima del tope, por lo que en Codex el arranque llega recortado. user-prompt-submit entrega a Codex la instrucción ToolSearch de Claude Code (3455 caracteres sin efecto en ese host). Detalle en docs/evidence/hcd076/baseline.md.
- 2026-12-03 21:41 -05:00 · tarea 2 · manual · caducada
      Línea base Bash en proyecto y HOME temporales, tool_output_compression true solo en el proyecto, codex-cli 0.167.0. Muestra A (salida repetitiva go test -v, 63493 caracteres) y B (git log -p real, 29818): codex-shell no emite nada por la guarda de versión, llega el original entero. Referencia con dialecto claude y mismo texto: A sin reducción, B 27977 con referencia recuperable (-6,2%). Payloads guardados en /tmp/hcd076-base.MTjWg8 para repetir en la tarea 12. Detalle en docs/evidence/hcd076/baseline.md.
- 2026-12-03 21:47 -05:00 · tarea 3 · manual · caducada
      Sonda aislada Codex codex-cli 0.167.0: CODEX_HOME temporal, proveedor Responses sintético en 127.0.0.1, hook PostToolUse ^Bash$ propio que responde continue:false con stopReason HCD076_REDUCED_SYNTHETIC, confianza por --dangerously-bypass-hook-trust solo en esa invocación; ~/.codex sin tocar. En codex exec y en la TUI conducida en PTY, el function_call_output del turno principal que recibe el proveedor es HCD076_REDUCED_SYNTHETIC (24 caracteres) sin el original; sin confianza del hook no se ejecuta. Payload: tool_name Bash, tool_response cadena (mismo contrato que 0.166.0). Codex ya recorta exec_command a ~10000 tokens antes del hook. Detalle en docs/evidence/hcd076/codex-0.167.0.md y scripts en docs/evidence/hcd076/probe/.
- 2026-12-03 21:47 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD076CodexShellVersionMatchesProbe$' -count=1` (salida 1)
      --- FAIL: TestHCD076CodexShellVersionMatchesProbe (0.00s)
          hcd076_test.go:10: versión observada rechazada: "codex-cli 0.167.0\n"
          hcd076_test.go:10: versión observada rechazada: " codex-cli 0.167.0 "
      FAIL
      FAIL	mem/adapters/primary/setup	0.265s
      ok  	mem/adapters/primary/cli	0.273s [no tests to run]
      FAIL
- 2026-12-03 21:47 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD076CodexShellVersionMatchesProbe$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.259s
      ok  	mem/adapters/primary/cli	0.282s [no tests to run]
- 2026-12-03 21:48 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexShellStatus$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd076_doctor_test.go:23:10: undefined: codexInstalledVersion
      adapters/primary/cli/hcd076_doctor_test.go:24:2: undefined: codexInstalledVersion
      adapters/primary/cli/hcd076_doctor_test.go:25:21: undefined: codexInstalledVersion
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-03 21:49 -05:00 · tarea 5 · falló · caducada · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexShellStatus$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd076_doctor_test.go:23:10: undefined: codexInstalledVersion
      adapters/primary/cli/hcd076_doctor_test.go:24:2: undefined: codexInstalledVersion
      adapters/primary/cli/hcd076_doctor_test.go:25:21: undefined: codexInstalledVersion
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-03 21:49 -05:00 · tarea 5 · falló · caducada · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexShellStatus$' -count=1` (salida 1)
      --- FAIL: TestHCD076DoctorCodexShellStatus (0.00s)
          hcd076_doctor_test.go:47: versión no admitida: "codex-cli 0.168.0 no verificada para el hook shell: no se registra ni actúa"
      FAIL
      FAIL	mem/adapters/primary/cli	0.365s
      FAIL
- 2026-12-03 21:49 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexShellStatus$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.358s
- 2026-12-03 21:49 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD076ToolOutputCompressionExplicit$' -count=1` (salida 1)
      --- FAIL: TestHCD076ToolOutputCompressionExplicit (0.00s)
          hcd076_doctor_test.go:39: versión verificada sin indicación de activación: "solo en origen; sustitución externa deshabilitada por gomemory; soporte del host actual sin verificar (rechazo histórico en Codex 0.159.0)"
      FAIL
      FAIL	mem/adapters/primary/cli	0.278s
      FAIL
- 2026-12-03 21:49 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD076ToolOutputCompressionExplicit$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.331s
- 2026-12-03 21:50 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD076CodexShellKeepsSmallAndExactReads$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.300s
- 2026-12-03 21:50 -05:00 · tarea 11 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexMCPLimit$' -count=1` (salida 1)
      --- FAIL: TestHCD076DoctorCodexMCPLimit (0.00s)
          hcd076_doctor_test.go:21: Codex detectado sin límite MCP: "Codex: sustitución deshabilitada por gomemory; soporte actual sin verificar; no se infiere por registro o ejecución de hooks"
      FAIL
      FAIL	mem/adapters/primary/cli	0.275s
      FAIL
- 2026-12-03 21:50 -05:00 · tarea 11 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexMCPLimit$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.276s
- 2026-12-03 21:53 -05:00 · tarea 8 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestHCD076CodexContextBudgetSettings$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/hcd076_settings_test.go:14:28: repo.Read(root).CodexContextBudget undefined (type ports.SettingsData has no field or method CodexContextBudget)
      adapters/secondary/persistence/hcd076_settings_test.go:24:28: repo.Read(root).CodexContextBudget undefined (type ports.SettingsData has no field or method CodexContextBudget)
      adapters/secondary/persistence/hcd076_settings_test.go:33:28: repo.Read(root).CodexContextBudget undefined (type ports.SettingsData has no field or method CodexContextBudget)
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-03 21:53 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestHCD076CodexContextBudgetSettings$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.299s
- 2026-12-03 21:54 -05:00 · tarea 10 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD076CodexSessionStartHookAgent$' -count=1` (salida 1)
      --- FAIL: TestHCD076CodexSessionStartHookAgent (0.00s)
          hcd076_codex_hooks_test.go:21: comando canónico = "mem hook session-start"
      FAIL
      FAIL	mem/adapters/primary/cli	0.295s
      FAIL
- 2026-12-03 21:54 -05:00 · tarea 10 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD076CodexSessionStartHookAgent$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.367s
- 2026-12-03 21:55 -05:00 · tarea 9 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestHCD076SessionStartCodexBudget$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hcd076_session_start_test.go:40:13: undefined: sessionStartLimit
      adapters/primary/cli/hcd076_session_start_test.go:46:13: undefined: fitHookSectionsLimit
      adapters/primary/cli/hcd076_session_start_test.go:51:20: undefined: fitHookSectionsLimit
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-03 21:55 -05:00 · tarea 9 · verde · caducada · `go test ./adapters/primary/cli -run '^TestHCD076SessionStartCodexBudget$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.415s
- 2026-12-03 21:56 -05:00 · tarea 12 · manual · caducada
      Medición después con binario del árbol y mismos proyecto, HOME y payloads de la línea base, codex-cli 0.167.0. Arranque: --agent codex sin ajuste 2863 = sin --agent con ajuste 2863 (otros agentes sin cambio); --agent codex con codex_context_budget 1500 → 368 (≤1500). La subida 2235→2863 respecto a la línea base se debe a sesiones acumuladas por los hooks en el proyecto temporal, no al cambio. Bash codex-shell: muestra B git log -p 29818 → stopReason 28114 con referencia (−5,7%), muestra A repetitiva sin reducción (llega entera). user-prompt-submit sin cambio (3455, instrucción ToolSearch de Claude, fuera de alcance). Ahorro modesto y acotado por el recorte nativo de Codex (~10000 tokens); no se afirma más. Detalle en docs/evidence/hcd076/after.md.
- 2026-12-03 21:56 -05:00 · tarea 13 · falló · caducada · `go vet ./... && go test ./...` (salida 1)
      ok  	mem/adapters/secondary/hostbind	0.301s
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	0.568s
      ok  	mem/adapters/secondary/persistence	31.455s
      ok  	mem/adapters/secondary/release	0.611s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.248s
      ok  	mem/adapters/secondary/speckit	0.169s
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	0.154s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	48.722s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.396s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	1.227s
      ok  	mem/tests/contract	119.888s
      ok  	mem/tests/integration	60.944s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-03 21:59 -05:00 · tarea 13 · verde · vigente · `go vet ./... && go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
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
      ok  	mem/tests/contract	116.957s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
- 2026-12-03 22:01 -05:00 · tarea 1 · manual · vigente
      Revalidación por caducidad: la observación de docs/evidence/hcd076/baseline.md (tarea 1) mide el arranque antes del cambio y no varía; codex-cli sigue en 0.167.0.
- 2026-12-03 22:01 -05:00 · tarea 2 · manual · vigente
      Revalidación por caducidad: la observación de docs/evidence/hcd076/baseline.md (tarea 2) mide Bash antes del cambio y no varía; payloads conservados en /tmp/hcd076-base.MTjWg8.
- 2026-12-03 22:01 -05:00 · tarea 3 · manual · vigente
      Revalidación por caducidad: la sonda de docs/evidence/hcd076/codex-0.167.0.md prueba el contrato del host Codex, que no depende del código de gomemory; codex --version sigue siendo codex-cli 0.167.0.
- 2026-12-03 22:01 -05:00 · tarea 12 · manual · vigente
      Revalidación por caducidad: la medición de docs/evidence/hcd076/after.md se hizo con un binario construido después del último cambio de código de producción; desde entonces solo cambió un test (hcd001_diagnostic_test.go), así que las cifras representan el código actual.
- 2026-12-03 22:01 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/setup ./adapters/primary/cli -run '^TestHCD076CodexShellVersionMatchesProbe$' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.211s
      ok  	mem/adapters/primary/cli	0.347s [no tests to run]
- 2026-12-03 22:01 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexShellStatus$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.368s
- 2026-12-03 22:01 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD076ToolOutputCompressionExplicit$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.438s
- 2026-12-03 22:01 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD076CodexShellKeepsSmallAndExactReads$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.352s
- 2026-12-03 22:01 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestHCD076CodexContextBudgetSettings$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.231s
- 2026-12-03 22:01 -05:00 · tarea 9 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD076SessionStartCodexBudget$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.365s
- 2026-12-03 22:02 -05:00 · tarea 10 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD076CodexSessionStartHookAgent$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.352s
- 2026-12-03 22:02 -05:00 · tarea 11 · verde · vigente · `go test ./adapters/primary/cli -run '^TestHCD076DoctorCodexMCPLimit$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.346s

## Siguiente
Cerrada con aprobación sobre la revisión f55a82fc1f2c.
