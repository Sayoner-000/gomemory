# El historial HCD se mantiene solo al consultarlo

ID: HCD-082
Tipo: evolution
Carril: fast
Motivo: cambio acotado con el diseño ya decidido por la persona (memoria 2385): solo crea y actualiza fichas; sin decisiones interdependientes

## Intención
Que la persona nunca tenga que ejecutar `mem hcd index --apply`. `mem hcd history`, la tool `hcd_history` y `get_plan_context` (CLI y MCP) crean y actualizan las fichas del historial antes de responder, sin borrar memorias. Además, cada respuesta de una aclaración queda registrada con su significado, no solo con el número de la opción.

Origen (memoria 2385, medido en mem 2.65.0 con `mem hcd index` en vista previa): 13 auditorías de `docs/audits` y 5 unidades (HCD-048, 049, 050, 063 y 064) sin ficha; 11 fichas desfasadas porque `HCD.recorded` solo actúa en las mutaciones del motor y descarta sus errores; y 12 memorias sueltas de pasos. `mem hcd index` tarda unos 40 ms con 81 unidades y 25 auditorías. En HCD-081, las respuestas de Q1–Q3 quedaron como «→ 3», «→ 4» y «→ 1», ilegibles en la ficha, y el motor no deja corregir una aclaración resuelta.

## Alcance
Incluido: (1) `usecases.IndexHistory.Refresh`: crea las fichas que faltan y actualiza las desfasadas de unidades y auditorías, por la misma vía que `Run` con `apply`, pero sin retirar memorias de pasos (decisión de la persona, memoria 2385: «que solo cree y actualice, porque esa parte únicamente añade información»). Sin cambios, no escribe nada. (2) `usecases.HistoryQuery.List`, por la que pasan `mem hcd history` y la tool `hcd_history`, ejecuta `Refresh` antes de leer. Es de mejor esfuerzo: si falla, se lee el historial tal como esté. (3) `buildPlanContextDocFull` (`adapters/primary/cli/cmd_plan_context.go`), por la que pasan `mem plan-context` y la tool `get_plan_context`, ejecuta el mismo `Refresh` de mejor esfuerzo antes de armar el documento. (4) El mensaje de historial vacío deja de pedir `mem hcd index --apply`. (5) `mem hcd index` sigue como está: vista previa sin `--apply` y retirada de memorias de pasos con `--apply`. (6) Respuestas de aclaraciones con significado (Q1): `HCD.Clarify` rechaza con error de validación una respuesta que, sin espacios ni puntuación final, sea solo un número o una letra de opción, con o sin la palabra «opción» («2», «b», «2)», «opción 1»). El mensaje pide registrar «N — texto de la opción», y la aclaración queda abierta. Una respuesta corta con texto («sí, en ambos», «3 — en ambos») se acepta. La skill `hcd-clarify` (`infrastructure/templates/hcd/hcd-clarify/SKILL.md`) enseña ese formato: la persona contesta con el número y el agente registra el número y el texto de la opción. (7) Pruebas de cada criterio y CHANGELOG.
Excluido: (1) retirar memorias de pasos de forma automática (sigue explícito en `mem hcd index --apply`); (2) refrescar en `get_context`, `search_memories` u otras lecturas generales de memoria; (3) reescribir las respuestas ya registradas, como las de HCD-081; (4) cambiar el formato de las fichas; (5) commit y release.

## ¿Qué pasa si no lo hacemos?
El historial que se consulta antes de decidir (regla 13) queda incompleto sin que nadie lo note. Hoy faltan 13 auditorías y 5 unidades, y 11 fichas muestran un estado viejo, como el Alcance de HCD-081 antes de su cierre. Una decisión puede contradecir otra anterior porque la ficha no aparece, y la única reparación es un comando que la persona no debería tener que recordar.

## Alternativa más barata
Ejecutar `mem hcd index --apply` desde un hook de inicio de sesión o desde `close`. Se descarta porque también retiraría memorias en segundo plano, sin que nadie lo vea, y porque no cubre las ediciones del documento entre pasos ni las auditorías nuevas. Refrescar justo al leer cubre todos los casos y cuesta unos 40 ms, y solo en las lecturas del historial y del contexto de plan.

## Aclaraciones
- [x] Q1. ¿El motor rechaza una respuesta de aclaración que sea solo el número o la letra de una opción («2», «b») y pide incluir su texto, o basta con la instrucción de la skill hcd-clarify de registrar «N — texto de la opción»? → opción 1 — el motor rechaza una respuesta que sea solo el número o la letra de una opción y pide incluir su texto; la skill hcd-clarify enseña el formato «N — texto de la opción»

## Checklist
- [x] 1. Añadir `IndexHistory.Refresh`, que crea y actualiza fichas sin retirar memorias de pasos → `go test ./application/usecases -run '^TestIndexHistory_RefreshNoRetiraPasos$'`
- [x] 2. Refrescar el historial en `HistoryQuery.List` con mejor esfuerzo → `go test ./adapters/primary/cli/hcd -run '^TestHistory_SeRefrescaAlConsultar$'`
- [x] 3. Refrescar el historial en `buildPlanContextDocFull` con mejor esfuerzo → `go test ./adapters/primary/cli -run '^TestPlanContext_RefrescaElHistorial$'`
- [x] 4. Conectar el refresco en el contenedor para `mem hcd history` → `go test ./tests/integration -run '^TestHCDHistory_SeRefrescaSolo$'`
- [x] 5. Quitar `mem hcd index --apply` del mensaje de historial vacío → `go test ./adapters/primary/cli/hcd -run '^TestHistory_VacioNoPideIndexar$'`
- [x] 6. Rechazar en `HCD.Clarify` una respuesta que sea solo el número o la letra de una opción → `go test ./application/usecases -run '^TestHCDClarify_RechazaSoloLaOpcion$'`
- [x] 7. Enseñar en la skill `hcd-clarify` el formato «N — texto de la opción» → `grep -q 'N — texto de la opción' infrastructure/templates/hcd/hcd-clarify/SKILL.md`
- [x] 8. Documentar el cambio en el CHANGELOG → `grep -q 'HCD-082' CHANGELOG.md`
- [x] 9. Pasar la regresión completa → `go vet ./... && go test -race ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-06 07:45 -05:00 · tarea 1 · rojo observado · caducada · `go test ./application/usecases -run '^TestIndexHistory_RefreshNoRetiraPasos$'` (salida 1)
      --- FAIL: TestIndexHistory_RefreshNoRetiraPasos (0.16s)
          index_history_refresh_test.go:38: refresh = {Applied:false Units:0 Audits:0 Created:0 Updated:0 Unchanged:0 Deleted:0 DeletedIDs:[]}, se esperaban 2 fichas creadas y 0 retiradas
      FAIL
      FAIL	mem/application/usecases	0.502s
      FAIL
- 2026-12-06 07:45 -05:00 · tarea 1 · verde · caducada · `go test ./application/usecases -run '^TestIndexHistory_RefreshNoRetiraPasos$'` (salida 0)
      ok  	mem/application/usecases	0.398s
- 2026-12-06 07:45 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli/hcd -run '^TestHistory_VacioNoPideIndexar$'` (salida 1)
      --- FAIL: TestHistory_VacioNoPideIndexar (0.17s)
          history_refresh_test.go:51: mensaje vacío = "Sin fichas en el historial (indexa con mem hcd index --apply)\n"
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	0.368s
      FAIL
- 2026-12-06 07:45 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/cli/hcd -run '^TestHistory_SeRefrescaAlConsultar$'` (salida 1)
      --- FAIL: TestHistory_SeRefrescaAlConsultar (0.17s)
          history_refresh_test.go:29: history sin indexar = 0 [], se esperaban 2 fichas
      FAIL
      FAIL	mem/adapters/primary/cli/hcd	0.368s
      FAIL
- 2026-12-06 07:45 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli/hcd -run '^TestHistory_SeRefrescaAlConsultar$'` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.486s
- 2026-12-06 07:45 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli/hcd -run '^TestHistory_VacioNoPideIndexar$'` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.346s
- 2026-12-06 07:46 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestPlanContext_RefrescaElHistorial$'` (salida 1)
      --- FAIL: TestPlanContext_RefrescaElHistorial (0.00s)
          plan_context_refresh_test.go:43: falla=false: el historial se refrescó 0 veces, se esperaba 1
          plan_context_refresh_test.go:43: falla=true: el historial se refrescó 0 veces, se esperaba 1
      FAIL
      FAIL	mem/adapters/primary/cli	0.277s
      FAIL
- 2026-12-06 07:46 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run '^TestPlanContext_RefrescaElHistorial$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.272s
- 2026-12-06 07:46 -05:00 · tarea 4 · rojo observado · caducada · `go test ./tests/integration -run '^TestHCDHistory_SeRefrescaSolo$'` (salida 1)
      --- FAIL: TestHCDHistory_SeRefrescaSolo (0.94s)
          hcd_history_refresh_test.go:53: falta la ficha hcd/HCD-007; fichas: map[]
          hcd_history_refresh_test.go:53: falta la ficha audit/docs/audits/2026-12-06-qa.md; fichas: map[]
      FAIL
      FAIL	mem/tests/integration	4.103s
      FAIL
- 2026-12-06 07:46 -05:00 · tarea 4 · verde · caducada · `go test ./tests/integration -run '^TestHCDHistory_SeRefrescaSolo$'` (salida 0)
      ok  	mem/tests/integration	1.231s
- 2026-12-06 07:46 -05:00 · tarea 6 · rojo observado · caducada · `go test ./application/usecases -run '^TestHCDClarify_RechazaSoloLaOpcion$'` (salida 1)
      --- FAIL: TestHCDClarify_RechazaSoloLaOpcion (0.61s)
          hcd_clarify_option_test.go:26: respuesta "2": error <nil>, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta " 3 ": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "b": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "B)": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "2.": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "(1)": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "opción 1": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "Opción 2": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:26: respuesta "opcion b": error action not allowed: la aclaración Q1 ya está resuelta, se esperaba un rechazo de validación
          hcd_clarify_option_test.go:34: la aclaración debía seguir abierta: [{ID:Q1 Question:¿Dónde? Answer:2 Open:false}]
      FAIL
      FAIL	mem/application/usecases	0.818s
      FAIL
- 2026-12-06 07:47 -05:00 · tarea 6 · verde · caducada · `go test ./application/usecases -run '^TestHCDClarify_RechazaSoloLaOpcion$'` (salida 0)
      ok  	mem/application/usecases	0.995s
- 2026-12-06 07:47 -05:00 · tarea 7 · verde · caducada · `grep -q 'N — texto de la opción' infrastructure/templates/hcd/hcd-clarify/SKILL.md` (salida 0)
- 2026-12-06 07:47 -05:00 · tarea 8 · verde · caducada · `grep -q 'HCD-082' CHANGELOG.md` (salida 0)
- 2026-12-06 07:47 -05:00 · tarea 9 · falló · caducada · `go vet ./... && go test -race ./...` (salida 1)
      ok  	mem/adapters/secondary/persistence	165.059s
      ok  	mem/adapters/secondary/release	1.666s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.265s
      ok  	mem/adapters/secondary/speckit	1.168s
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	1.148s
      ?   	mem/application/ports	[no test files]
      --- FAIL: TestHCD061FingerprintPorComando (0.92s)
          hcd061_fingerprint_test.go:65: clarify answer: validation error: la respuesta "a" solo nombra una opción; regístrala como «N — texto de la opción» para que el historial la entienda
      FAIL
      FAIL	mem/application/usecases	138.253s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.666s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	5.002s
      ok  	mem/tests/contract	135.046s
      ok  	mem/tests/integration	197.521s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-06 07:51 -05:00 · tarea 9 · verde · vigente · `go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/application/usecases	104.425s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	(cached)
      ok  	mem/tests/contract	109.620s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
- 2026-12-06 07:53 -05:00 · tarea 1 · verde · vigente · `go test ./application/usecases -run '^TestIndexHistory_RefreshNoRetiraPasos$'` (salida 0)
      ok  	mem/application/usecases	0.317s
- 2026-12-06 07:53 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli/hcd -run '^TestHistory_SeRefrescaAlConsultar$'` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.448s
- 2026-12-06 07:53 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run '^TestPlanContext_RefrescaElHistorial$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.276s
- 2026-12-06 07:53 -05:00 · tarea 4 · verde · vigente · `go test ./tests/integration -run '^TestHCDHistory_SeRefrescaSolo$'` (salida 0)
      ok  	mem/tests/integration	1.173s
- 2026-12-06 07:53 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli/hcd -run '^TestHistory_VacioNoPideIndexar$'` (salida 0)
      ok  	mem/adapters/primary/cli/hcd	0.288s
- 2026-12-06 07:53 -05:00 · tarea 6 · verde · vigente · `go test ./application/usecases -run '^TestHCDClarify_RechazaSoloLaOpcion$'` (salida 0)
      ok  	mem/application/usecases	0.965s
- 2026-12-06 07:53 -05:00 · tarea 7 · verde · vigente · `grep -q 'N — texto de la opción' infrastructure/templates/hcd/hcd-clarify/SKILL.md` (salida 0)
- 2026-12-06 07:53 -05:00 · tarea 8 · verde · vigente · `grep -q 'HCD-082' CHANGELOG.md` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión 25dcac5364c5.
