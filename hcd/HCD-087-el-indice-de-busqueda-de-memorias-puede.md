# El índice de búsqueda de memorias puede desincronizarse sin aviso

ID: HCD-087
Tipo: fix
Carril: fast
Motivo: Fix acotado a persistencia y mem optimize; dos decisiones independientes que se aclaran una a una

## Intención
Que una memoria guardada no pueda quedar fuera de `mem search`, ni encontrarse por un texto que ya no tiene, sin que nadie lo sepa. La divergencia entre `memories` y su índice `memory_search` se detecta y `mem optimize` la repara.

Origen: hallazgo bajo (2) de la revisión de datos del 2026-12-06 (memoria 2383). `mem hcd history --file adapters/secondary/persistence/memory.go` no tiene ninguna unidad que decidiera tragar estos errores. El comentario de `upsertMemorySearch` los justifica solo para el caso en que `memory_search` no existe (build sin FTS5).

## Reproducción
`upsertMemorySearchTx` y `upsertMemorySearch` (`adapters/secondary/persistence/memory.go:160-187`) descartan el error de las dos sentencias sobre `memory_search`. Las llaman `insertMemory` (dentro de la transacción de la memoria, líneas 107 y 127), `UpdateMemoryContent` (línea 439, fuera de transacción y después del `UPDATE`) e `ImportMemory` (línea 585). Si la escritura del índice falla con la tabla FTS5 presente, la memoria se guarda igual. Como `SearchMemories` solo cae a `LIKE` cuando la ruta FTS da error y no cuando da cero resultados, esa memoria no aparece en `mem search`; si lo que falló fue la actualización, se sigue encontrando por su texto anterior. Nada lo detecta: `limpiarIndiceDeMemorias` y `mem optimize` solo retiran filas del índice sin memoria. Para verlo con datos sintéticos: en una base temporal, forzar el fallo de la escritura del índice mediante un punto de inyección, guardar una memoria con una palabra única y buscarla con `SearchMemories`: devuelve cero resultados y `mem optimize` no informa nada. En la base real de este proyecto (1790 memorias, consulta de solo lectura del 2026-12-07) hay 0 filas que falten, 0 desfasadas y 0 huérfanas: el riesgo es latente.

## Alcance
Incluido: (1) el guardado no se bloquea cuando falla la escritura del índice (Q1): `insertMemory`, `UpdateMemoryContent` e `ImportMemory` siguen guardando la memoria, y la divergencia la detecta el diagnóstico y la repara la reconciliación; `upsertMemorySearch*` pasa a devolver el error para que una prueba pueda observarlo, y los llamadores lo ignoran a propósito con un comentario que remite a esta unidad; (2) `MaintenanceRepository` gana `ReconcileSearchIndex(ctx, project, dryRun) (int64, error)`: cuenta (con `dryRun`) o repara las memorias del proyecto sin fila en `memory_search` o con fila desfasada, comparando por `rowid = memories.id`; sin FTS5 devuelve 0 sin error; `OptimizeStorage` (`adapters/secondary/persistence/optimize_storage.go`) añade las filas que faltan y reescribe las desfasadas, comparando por `rowid = memories.id` (14 ms en la base real), y lo cuenta en un campo nuevo de `domain.StorageOptimizationReport` que respeta `--dry-run` y entra en `TotalCleaned`; las huérfanas siguen como hoy; (3) `mem doctor` (Q2) usa `ReconcileSearchIndex` en modo de solo cuenta, lo muestra en la sección de almacenamiento y en `--json` (clave `search_index`), y una cuenta mayor que cero suma un problema, así que `--strict` falla; `mem doctor --fix` añade la acción de proyecto «reparar el índice de búsqueda de memorias», que llama a `ReconcileSearchIndex` sin `dryRun`, y el diagnóstico posterior la ve en cero; el diagnóstico no escribe nada (HCD-086); (4) pruebas con un punto de inyección para el fallo de la escritura del índice y con filas borradas o alteradas a mano en una base temporal; (5) CHANGELOG, manual (`mem optimize`) y `docs/DATABASE.md`.

Excluido: (1) cambiar el esquema de `memory_search` o pasar a un índice con `content=` externo; (2) el caso sin FTS5, que sigue cayendo a `LIKE`; (3) `code_search`, el índice de código; (4) cambiar la búsqueda para que caiga a `LIKE` cuando FTS no devuelve nada; (5) una reparación automática al abrir la base; (6) commit y release.

Normas: Constitución §5 (transacciones), §8 (un fallo no crítico puede no bloquear, pero deja rastro), §10 y §18; Playbook HCD-DEF-01, HCD-FLOW-02, HCD-TASK-01 y HCD-TDD-01.

## ¿Qué pasa si no lo hacemos?
Hoy no hay daño medido. Pero si el índice falla una vez (disco lleno a mitad de la escritura, un índice FTS dañado), esa memoria deja de existir para `mem search` y para todo lo que busca por texto, sin aviso y sin forma de repararla salvo reconstruir el índice a mano. El agente puede rehacer una decisión que ya estaba guardada.

## Alternativa más barata
Solo la reparación en `mem optimize`, sin tocar los guardados ni el doctor. Arregla la divergencia cuando alguien ejecuta `mem optimize`, pero nadie sabría que hace falta ejecutarlo. La decisión de (3) define cuánto se añade sobre esa base.


## Aclaraciones
- [x] Q1. Cuando falla la escritura del índice de búsqueda al guardar una memoria (con FTS5 presente), ¿qué debe pasar con el guardado? 1) Guardar igual y que la divergencia la detecte el diagnóstico y la repare mem optimize (recomendada: el índice es un dato derivado y reconstruible; bloquear haría que un índice dañado impidiera guardar cualquier memoria, como decidió HCD-081 Q4 para las entregas). 2) Revertir y devolver error, para que memorias e índice no diverjan nunca. 3) Guardar igual y devolver además un aviso al llamador (CLI y MCP), lo que cambia el contrato de InsertMemory. → 1 — Guardar igual y que la divergencia la detecte el diagnóstico y la repare mem optimize
- [x] Q2. ¿Qué debe mostrar mem doctor sobre la divergencia entre memories y su índice de búsqueda? 1) Contarla como problema (así --strict falla) y que mem doctor --fix la repare con la misma reconciliación de mem optimize (recomendada: una memoria invisible a la búsqueda es un fallo real y --fix ya repara lo que gestiona gomemory, HCD-063). 2) Contarla como problema con la sugerencia de ejecutar mem optimize, sin paso en --fix. 3) Solo una línea informativa que no cuenta como problema, como los stores vacíos de HCD-081. → 1 — Contarla como problema (--strict falla) y que mem doctor --fix la repare con la misma reconciliación de mem optimize

## Checklist
- [x] 1. La reproducción ya no falla: una memoria cuyo índice no se escribió se guarda, `mem optimize` la repara y `SearchMemories` la encuentra → `go test ./adapters/secondary/persistence -run '^TestSearchIndex_FalloAlGuardarSeReparaEnOptimize$' -count=1`
- [x] 2. Añadir `ReconcileSearchIndex`, que cuenta o repara filas que faltan y desfasadas, respeta `dryRun` y devuelve 0 sin FTS5 → `go test ./adapters/secondary/persistence -run '^TestReconcileSearchIndex$' -count=1`
- [x] 3. Contar el índice reparado en el informe de `OptimizeStorage` y en `TotalCleaned` → `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_ReparaIndiceDeBusqueda$' -count=1`
- [x] 4. Contar la divergencia como problema en `mem doctor` y en `--json`, sin escribir → `go test ./adapters/primary/cli -run '^TestDoctorSearchIndex$' -count=1`
- [x] 5. Reparar el índice con `mem doctor --fix` → `go test ./adapters/primary/cli -run '^TestDoctorFix_ReparaIndiceDeBusqueda$' -count=1`
- [x] 6. Documentar el cambio en CHANGELOG, manual y DATABASE → `grep -q 'HCD-087' CHANGELOG.md && grep -q 'search_index' docs/MANUAL.md && grep -q 'HCD-087' docs/DATABASE.md`
- [x] 7. Pasar la regresión completa → `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/secondary/persistence ./adapters/primary/cli -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 10:14 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestSearchIndex_FalloAlGuardarSeReparaEnOptimize$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/search_index_reconcile_test.go:32:10: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:33:2: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:35:2: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:44:9: rep.SearchIndexRepaired undefined (type domain.StorageOptimizationReport has no field or method SearchIndexRepaired)
      adapters/secondary/persistence/search_index_reconcile_test.go:45:59: rep.SearchIndexRepaired undefined (type domain.StorageOptimizationReport has no field or method SearchIndexRepaired)
      adapters/secondary/persistence/search_index_reconcile_test.go:76:12: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:83:11: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:87:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:99:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:106:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:106:15: too many errors
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-07 10:14 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestReconcileSearchIndex$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/search_index_reconcile_test.go:32:10: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:33:2: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:35:2: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:44:9: rep.SearchIndexRepaired undefined (type domain.StorageOptimizationReport has no field or method SearchIndexRepaired)
      adapters/secondary/persistence/search_index_reconcile_test.go:45:59: rep.SearchIndexRepaired undefined (type domain.StorageOptimizationReport has no field or method SearchIndexRepaired)
      adapters/secondary/persistence/search_index_reconcile_test.go:76:12: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:83:11: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:87:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:99:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:106:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:106:15: too many errors
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-07 10:14 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_ReparaIndiceDeBusqueda$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/search_index_reconcile_test.go:32:10: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:33:2: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:35:2: undefined: writeMemorySearchTx
      adapters/secondary/persistence/search_index_reconcile_test.go:44:9: rep.SearchIndexRepaired undefined (type domain.StorageOptimizationReport has no field or method SearchIndexRepaired)
      adapters/secondary/persistence/search_index_reconcile_test.go:45:59: rep.SearchIndexRepaired undefined (type domain.StorageOptimizationReport has no field or method SearchIndexRepaired)
      adapters/secondary/persistence/search_index_reconcile_test.go:76:12: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:83:11: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:87:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:99:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:106:15: undefined: ReconcileSearchIndex
      adapters/secondary/persistence/search_index_reconcile_test.go:106:15: too many errors
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-07 10:15 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestSearchIndex_FalloAlGuardarSeReparaEnOptimize$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.205s
- 2026-12-07 10:15 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestReconcileSearchIndex$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.184s
- 2026-12-07 10:15 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_ReparaIndiceDeBusqueda$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.181s
- 2026-12-07 10:15 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestDoctorSearchIndex$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/cmd_doctor_search_index_test.go:35:10: undefined: withSearchIndex
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-07 10:15 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestDoctorFix_ReparaIndiceDeBusqueda$' -count=1` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/cmd_doctor_search_index_test.go:35:10: undefined: withSearchIndex
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-07 10:16 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run '^TestDoctorSearchIndex$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.263s
- 2026-12-07 10:16 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run '^TestDoctorFix_ReparaIndiceDeBusqueda$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.274s
- 2026-12-07 10:17 -05:00 · tarea 6 · rojo observado · caducada · `grep -q 'HCD-087' CHANGELOG.md && grep -q 'search_index' docs/MANUAL.md && grep -q 'HCD-087' docs/DATABASE.md` (salida 1)
- 2026-12-07 10:17 -05:00 · tarea 6 · verde · vigente · `grep -q 'HCD-087' CHANGELOG.md && grep -q 'search_index' docs/MANUAL.md && grep -q 'HCD-087' docs/DATABASE.md` (salida 0)
- 2026-12-07 10:17 -05:00 · tarea 7 · verde · vigente · `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/secondary/persistence ./adapters/primary/cli -count=1` (salida 0)
      ok  	mem/adapters/secondary/i18n	0.138s
      ok  	mem/adapters/secondary/launcher	0.526s
      ok  	mem/adapters/secondary/persistence	28.084s
      ok  	mem/adapters/secondary/release	0.565s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.187s
      ok  	mem/adapters/secondary/speckit	0.132s
      ok  	mem/adapters/secondary/tokens	0.121s
      ok  	mem/adapters/secondary/usage	0.111s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	31.565s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.277s
      ok  	mem/domain/i18n	0.119s
      ok  	mem/infrastructure	1.296s
      ok  	mem/tests/contract	84.136s
      ok  	mem/tests/integration	41.404s
      ?   	mem/version	[no test files]
      ok  	mem/adapters/secondary/persistence	143.024s
      ok  	mem/adapters/primary/cli	70.072s
- 2026-12-07 10:21 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestSearchIndex_FalloAlGuardarSeReparaEnOptimize$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.328s
- 2026-12-07 10:21 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestReconcileSearchIndex$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.303s
- 2026-12-07 10:21 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_ReparaIndiceDeBusqueda$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.386s
- 2026-12-07 10:21 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -run '^TestDoctorSearchIndex$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.293s
- 2026-12-07 10:21 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli -run '^TestDoctorFix_ReparaIndiceDeBusqueda$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.252s

## Siguiente
Cerrada con aprobación sobre la revisión 9c217bb9a630.
