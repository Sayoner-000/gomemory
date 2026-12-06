# Retención de entregas por sesión y stores vacíos del almacén global

ID: HCD-081
Tipo: technical
Carril: full
Motivo: borra datos del usuario (stores) y abre decisiones interdependientes: criterio de store vacío, superficie del comando y confirmación

## Intención
Que el almacén de gomemory deje de crecer sin límite con datos que ya no sirven. Las entregas por sesión (`delivered_blocks`, `context_deliveries`) se retiran al cerrar la sesión. Un comando inexistente no crea un store. Los stores vacíos ya acumulados se pueden retirar de forma segura y con confirmación.

Origen: revisión DDIA del 2026-12-06 (memoria 2383, hallazgos M-1 y M-2), medida sobre la base real:
- M-1: `delivered_blocks` tiene 17.047 filas y 17.013 (99,8 %) son de sesiones cerradas. Ocupa 4,4 MB con su autoíndice, el 17 % de una base de 26 MB. `context_deliveries` tiene 334 filas, todas de sesiones cerradas. Solo `Reset` de la sesión activa las borra (`adapters/secondary/persistence/delivered_blocks.go`).
- M-2: `~/.local/share/gomemory/projects` tiene 922 stores. Con el criterio final de esta unidad (Alcance 5), medido sobre copias, 678 son retirables y ocupan 365 MB de 603 MB (medido excluyendo solo los 7 con `root` hacia una ruta existente; con la regla final, que excluye todo store con `root`, la cifra puede bajar como mucho en 2). Otros 11 son recientes y 225 tienen datos. Reproducido: `mem comando-inexistente` en un directorio nuevo crea un store de 540 KB (4 KB de base y 515 KB de WAL sin volcar). El motivo es que `infrastructure/main.go` llama a `NewContainer` (`persistence.Open` → `EnsureDir` + `migrate`) antes de que `cli.Run` sepa que el comando no existe, y `Run` sale con `os.Exit(1)` sin cerrar la base.

## Alcance
Incluido: (1) `EndSession` (`adapters/secondary/persistence/session.go`), punto único que cierra sesiones, pasa a una transacción: fija `ended_at` y borra las filas de esa sesión en `delivered_blocks` y `context_deliveries`. Si `UPDATE` no afecta ninguna fila (sesión ya cerrada o inexistente), se revierte y devuelve el mismo error que hoy, sin borrar nada. Un error del `UPDATE` dentro de la transacción se devuelve tal cual, como hoy. La apertura de la transacción pasa por un punto de inyección del paquete para probar su fallo. Si el `UPDATE` de reserva que sigue a un fallo de confirmación afecta a cero filas pero la sesión ya tiene `ended_at`, se considera éxito (la confirmación sí se aplicó). Si falla la apertura de la transacción, el borrado de las entregas o su confirmación, se revierte lo que haya y la sesión se cierra con el `UPDATE` de hoy, fuera de transacción (Q4); el barrido (2) recoge esas filas después. La garantía es que un fallo del borrado nunca impide un cierre que hoy funcionaría. Si también falla ese `UPDATE` (disco lleno, E/S persistente), `EndSession` devuelve error como hoy. Así se evita que la limpieza bloquee el cierre: las entregas se pueden regenerar, y un error ahí bloquearía la rotación de sesiones, porque `conversation.go` y el hook tratan un error de `End` como «no cerrar». Un `Mark` concurrente que resolvió la sesión antes del cierre puede insertar después; esas filas las recoge el barrido (2). (2) Barrido de entregas huérfanas: borra las filas de `delivered_blocks` y `context_deliveries` cuyo `session_id` no es una sesión abierta (cerrada o inexistente). Corre con la misma sentencia en dos sitios (Q1): una vez tras confirmar la migración que sube a schema 15 (sin cambio de catálogo; fuera de su transacción y de mejor esfuerzo, como `limpiezaUnica`: un fallo no impide abrir la base y lo repara el siguiente `mem optimize`) y en `persistence.OptimizeStorage`, al que llegan `mem optimize` y la TUI. Cuenta en `domain.StorageOptimizationReport` y respeta `--dry-run` (informa sin borrar). Subir a schema 15 hace que `limpiezaUnica` ejecute VACUUM una vez por store la primera vez que lo abre el binario nuevo (medido: 0,14 s sobre 26 MB). (3) `infrastructure/main.go` y `adapters/primary/cli/dispatcher.go`: un comando que el despachador no conoce sale con código 1 y el mismo error en stderr que hoy, sin abrir ni crear la base. `cli.IsCommand` es la fuente única de nombres conocidos: incluye los casos del despachador y las rutas que `main.go` atiende antes (`code-refresh`). Una prueba recorre con `go/parser` los `case` del `switch` de `cli.Run` y exige que cada uno esté en ella; otra, en `infrastructure`, exige lo mismo para cada entrada de `rootIndependentCommands`. (4) `mem gc --empty-stores` (Q2): lista los stores retirables con su tamaño y el total, pide confirmación (cualquier respuesta distinta de «sí» o «si» deja todo intacto) y la omite con `--yes`. Combinarlo con `--older-than-days`, `--project`, `--all` o `--type`, que se refieren a memorias, es un error de uso (código 2). La detección mira los argumentos originales, porque `ParseGCFlags` añade `--older-than-days 90` por defecto. (5) Un store es retirable si cumple todo esto: (a) no es el proyecto actual; (b) no tiene archivo `root`. `mem uninstall` y `mem doctor` descubren por ese registro los proyectos instalados, y «la ruta ya no existe» no distingue un proyecto borrado de uno en un volumen desmontado, así que todo store con `root` queda fuera, apunte a donde apunte (hoy 9 de 922); (c) ni `mem.db` ni `mem.db-wal` se modificaron en los últimos 7 días (umbral fijo, Q3), filtro barato que va antes de abrir nada; (d) la base se abre en solo lectura y toda tabla con filas está en esta lista exacta de tablas derivadas o efímeras: `code_files`, `code_nodes`, `code_edges`, `code_pending_calls`, `code_search` y sus tablas internas `code_search_data`, `code_search_idx`, `code_search_content`, `code_search_docsize` y `code_search_config`, `memory_search` y sus internas (`_data`, `_idx`, `_content`, `_docsize`, `_config`), `delivered_blocks`, `context_deliveries`, `channel_activity`, `hook_guard_events`, `compression_stats`, `compression_tuning`, `sqlite_sequence`, `sqlite_stat1` y `sqlite_stat4`. Cualquier otra tabla con filas (`usage_records`, `compression_originals`, `memories`, `sessions`, una tabla de un binario más nuevo…) hace que el store no sea retirable. (6) La evaluación abre la base original sin migrar ni copiar. Si `-wal` no existe o está vacío, la abre con `immutable=1`, que no crea `-wal` ni `-shm`. Si `-wal` tiene contenido, la abre con `mode=ro`, que lee las filas que solo están en el WAL. Medido: no cambia el contenido ni la fecha de `mem.db` ni de `-wal`, pero puede crear `-shm`, que no guarda datos y no cuenta para el umbral. Ese `-shm` no se borra después, porque otro proceso que abriera la base entretanto lo estaría usando. Un directorio sin `mem.db`, o una base que no abre o no se lee, se informa como omitido y no se retira. (7) Retirada de cada store, en este orden. Primero, un store con la base abierta por otro proceso no se retira (Q5). En Unix se abre o crea `mem.db-shm` (O_CREATE, 0600) y se intenta tomar sin espera un bloqueo exclusivo de escritura (`fcntl`) sobre su byte 128. Es el byte DMS (`UNIX_SHM_DMS = 128` en el SQLite que embebe modernc v1.62.0), que cada conexión WAL mantiene con bloqueo compartido mientras la base está abierta. Si no se obtiene, el store se informa como «en uso» y queda intacto. Si se obtiene, se mantiene hasta terminar el borrado: mientras tanto, otro proceso que intente abrir la base recibe un error de base ocupada en vez de escribir en archivos desvinculados. Medido el 2026-12-06: con una conexión abierta en otro proceso, el bloqueo falla; tras cerrarla, se obtiene. El bloqueo `fcntl` es por proceso, así que no detecta conexiones del propio proceso; es seguro porque (a) excluye el proyecto actual y la conexión de la evaluación (6) se cierra antes. Las pruebas de este caso usan un proceso aparte. Después se vuelven a comprobar las fechas de (c). Luego se renombra `projects/<clave>` a `<data home>/retiring/<clave>-<aleatorio>`, en el mismo sistema de archivos y fuera de `projects/`, para que ningún recorrido de `projects/` lo vea (`ListRegisteredProjects`, `HardenGlobalStore`, la evaluación, doctor y uninstall). Por último, se borra el renombrado. Si el renombrado falla (en Windows, archivos en uso), el store se informa como «en uso» y queda intacto. El renombrado pasa por un punto de inyección para probar ese fallo en cualquier sistema. Si el borrado queda a medias, se informa con la ruta de `retiring/`, y la siguiente ejecución de `mem gc --empty-stores` reintenta borrar lo que quede ahí. Las copias de seguridad en `backups/<clave>` no se tocan. (8) `mem doctor` añade una fila informativa: cuántos stores son retirables y cuánto ocupan, con la sugerencia `mem gc --empty-stores`. No cuenta como problema (ni con `--strict`) y `--fix` no borra nada. En `--json`, `doctorJSON` gana la clave `empty_stores` con `{"count": n, "bytes": b}`, omitida cuando no hay ninguno. Sin stores retirables, la fila no aparece. (9) Comprobación de que `go test ./...` no crea stores en el data home real: se cuentan los directorios de `projects/` antes y después. Si aparece alguno, los paquetes responsables ganan un `TestMain` que fija `GOMEMORY_DATA_HOME` a un directorio temporal, y la cuenta se repite. (10) Pruebas de cada criterio, ayuda de `mem gc` y CHANGELOG.
Excluido: (1) retención de checkpoints, de `usage_records` y de memorias en general (decisiones aparte de la persona); (2) cambiar el formato de las marcas de tiempo, las claves foráneas o los índices (hallazgos B-3, B-5 y B-6); (3) cerrar la base en todas las rutas que terminan con `os.Exit` (hallazgo B-1): solo se cubre la del comando desconocido, que deja de abrir la base; (4) borrar stores con datos, aunque su proyecto ya no exista en disco; (5) cambios de esquema no aditivos, como convertir `delivered_blocks` en `WITHOUT ROWID`; (6) que `mem gc --empty-stores` deje de abrir la base del proyecto actual: se abre como en cualquier comando, y ese store nunca es retirable; (7) riesgo residual aceptado: gomemory no fija `SetConnMaxIdleTime` ni `SetConnMaxLifetime`, así que un proceso vivo conserva conexiones inactivas y mantiene el bloqueo DMS. Solo si el pool descarta todas sus conexiones (por ejemplo, tras `ErrBadConn`) el proceso deja de mantenerlo. Si después abre una conexión sobre un store ya retirado, el driver abre la ruta directamente, sin `EnsureDir` ni `migrate`, y sus escrituras fallan con error visible hasta que se reinicie: no hay pérdida silenciosa y lo retirado estaba vacío; (8) commit y release.

## ¿Qué pasa si no lo hacemos?
Cada sesión deja cientos de huellas de bloque que nadie vuelve a leer: hoy son el 17 % de la base del proyecto más usado y crecen con cada sesión. Cada invocación de `mem` en un directorio nuevo, incluso con un comando mal escrito, deja 540 KB permanentes. El almacén ya ocupa 603 MB, de los que 365 MB son stores retirables, y la persona no tiene un comando para limpiarlo sin el riesgo de borrar a mano un store con datos.

## Alternativa más barata
Documentar que se puede borrar a mano `projects/<clave>` y ejecutar un `DELETE` puntual. Se descarta porque borrar a mano no distingue un store vacío de uno con datos (225 stores tienen datos, muchos con nombres de prueba) ni de un proyecto instalado que aún no tiene memorias, y el crecimiento de `delivered_blocks` volvería en cada sesión. `EndSession` necesita una transacción nueva, pero con dos sentencias. Rechazar el comando desconocido antes de abrir la base es una comprobación de pertenencia a un conjunto.

## Historias
### US1. Las entregas de una sesión se retiran al cerrarla
Como persona que usa gomemory a diario, quiero que lo registrado como entregado en una sesión desaparezca al cerrarla, para que la base no crezca con datos que nadie vuelve a leer.
- C-01: Dado una sesión con filas en `delivered_blocks` y `context_deliveries` y otra sesión abierta con filas propias, cuando se cierra la primera con `EndSession`, entonces al confirmar no queda ninguna fila de la sesión cerrada en ninguna de las dos tablas y las de la sesión abierta siguen intactas.
- C-02: Dado una sesión ya cerrada o inexistente, cuando se llama a `EndSession`, entonces devuelve el mismo error que hoy y no borra ninguna fila de entregas.
- C-13: Dado una sesión abierta cuyo borrado de entregas falla (inyectado con un trigger `RAISE(ABORT)` sobre `DELETE` en `delivered_blocks`), cuando se llama a `EndSession`, entonces la sesión queda cerrada sin error y sus filas siguen ahí. Después se retira el trigger y se ejecuta el barrido de `OptimizeStorage`, y no queda ninguna fila suya. Dado un fallo inyectado al abrir la transacción de `EndSession`, cuando se llama, entonces la sesión queda cerrada sin error por el `UPDATE` de reserva.
- C-03: Dado una base con filas de entregas de sesiones cerradas, de sesiones inexistentes y de una sesión abierta, cuando se aplica el barrido (al migrar a schema 15 o en `mem optimize`), entonces solo quedan las de la sesión abierta. Con `mem optimize --dry-run` se informa el recuento sin borrar nada.

### US2. Un comando inexistente no crea un store
Como persona que escribe mal un comando de `mem`, quiero que el error no deje una base en el almacén global, para que el almacén solo contenga proyectos que realmente uso.
- C-04: Dado un directorio sin store, cuando se ejecuta `mem comando-inexistente`, entonces sale con código 1, stderr empieza con el mismo «Error: comando desconocido» que hoy y no aparece ningún directorio nuevo en `projects/`.
- C-05: Dado cada `case` del `switch` de `cli.Run` (leído con `go/parser`) y cada entrada de `rootIndependentCommands`, cuando se consulta `cli.IsCommand`, entonces lo reconoce.

### US3. Los stores vacíos se retiran de forma segura
Como persona con cientos de stores vacíos acumulados, quiero ver cuáles están vacíos y retirarlos con confirmación, para recuperar espacio sin arriesgar un store con datos.
- C-06: Dado un almacén con un store vacío de más de 7 días, uno con datos, uno vacío de menos de 7 días y uno vacío antiguo con archivo `root` (cuya ruta no existe), cuando se ejecuta `mem gc --empty-stores` y se responde algo distinto de «sí», entonces lista solo el primero con su tamaño, no borra nada, y `mem.db` y `-wal` de esos cuatro stores no cambian de contenido ni de fecha.
- C-07: Dado la misma situación, cuando se confirma la retirada (o se usa `--yes`), entonces desaparece solo el directorio del primero, su copia de seguridad en `backups/` se conserva y los otros tres siguen intactos.
- C-08: Dado un store vacío antiguo con filas en `usage_records`, `compression_originals` o una tabla que este binario no conoce, cuando se evalúa, entonces no es retirable.
- C-09: Dado un directorio de store sin `mem.db`, o con una base que no se puede abrir o leer, cuando se evalúa, entonces no es retirable y se informa como omitido.
- C-10: Dado un almacén con stores retirables, cuando se ejecuta `mem doctor` (también con `--strict`, `--fix` o `--json`), entonces informa cuántos son y cuánto ocupan (en JSON, `empty_stores.count` y `empty_stores.bytes`), sugiere `mem gc --empty-stores`, no cuenta como problema, no borra ningún store y no cambia el contenido ni la fecha de ningún `mem.db` o `-wal`. Sin stores retirables no muestra la fila ni la clave.
- C-11: Dado `mem gc --empty-stores` combinado con `--older-than-days`, `--project`, `--all` o `--type`, cuando se ejecuta, entonces sale con código 2 sin evaluar ni borrar nada.
- C-14: Dado un store retirable cuya base mantiene abierta otro proceso (en Unix), cuando se confirma la retirada, entonces ese store se informa como «en uso» y queda intacto, y al cerrar ese proceso una nueva ejecución sí lo retira. Dado un store retirable sin `-shm` previo, cuando se retira, entonces se crea `-shm`, se toma el bloqueo y el store desaparece.
- C-15: Dado un directorio en `retiring/` que quedó de una retirada a medias, cuando se ejecuta de nuevo `mem gc --empty-stores` con confirmación, entonces se borra; y ni `ListRegisteredProjects` ni la evaluación de stores lo ven nunca.
- C-12: Dado que el renombrado de un store retirable falla (inyectado en el punto de renombrado), cuando se confirma la retirada, entonces ese store se informa como «en uso», queda intacto y los demás se retiran.

## Aclaraciones
- [x] Q1. ¿Dónde corre la retirada del acumulado de entregas de sesiones ya cerradas: una vez en la migración (schema 15), en mem optimize o en ambos? → 3
- [x] Q2. ¿Qué superficie tiene el comando de retirada de stores vacíos: mem gc --empty-stores, mem project prune o aviso en mem doctor con reparación? → 4
- [x] Q3. ¿Cuántos días sin modificar debe tener un store vacío para poder retirarlo por defecto: 7, 30 o sin umbral? → 1
- [x] Q4. Si falla el borrado de las entregas al cerrar una sesión, ¿la sesión no se cierra (todo o nada) o se cierra igualmente y el barrido de mem optimize recoge las filas después? → 2 — cerrar igualmente; el barrido de la migración o de mem optimize recoge las filas después
- [x] Q5. Un proceso de larga vida (p. ej. mem mcp) puede tener abierta desde hace más de 7 días, sin escribir, la base de un store retirable; si escribe tras la retirada, esa escritura se pierde. ¿Se acepta ese riesgo residual o solo se retiran stores sin señal de uso posible? → 2 — detectar si la base está abierta (bloqueo DMS del -shm en Unix, renombrado en Windows) y saltarla como «en uso»

## Slices
### VS-01. Cerrar una sesión retira sus entregas sin bloquear el cierre
Tareas: 1, 2, 3
Criterios: C-01, C-02, C-13

### VS-02. El acumulado de entregas huérfanas se barre al migrar y en mem optimize
Tareas: 4, 5
Criterios: C-03

### VS-03. Un comando desconocido no crea un store
Tareas: 6, 7, 8
Criterios: C-04, C-05

### VS-04. Los stores vacíos se evalúan y se retiran de forma segura
Tareas: 9, 10, 11, 12
Criterios: C-06, C-07, C-08, C-09, C-11, C-12, C-14, C-15

### VS-05. mem doctor informa los stores retirables y la entrega queda documentada y sin regresiones
Tareas: 13, 14, 15
Criterios: C-10

## Checklist
- [x] 1. Cerrar la sesión en una transacción que borra sus entregas en `EndSession` → `go test ./adapters/secondary/persistence -run '^TestEndSession_RetiraEntregas$'`
- [x] 2. Conservar el error de hoy sin borrar entregas al cerrar una sesión cerrada o inexistente → `go test ./adapters/secondary/persistence -run '^TestEndSession_SesionCerradaNoBorraEntregas$'`
- [x] 3. Cerrar con el `UPDATE` de reserva cuando fallan el borrado o la apertura de la transacción → `go test ./adapters/secondary/persistence -run '^TestEndSession_CierraAunqueFalleLaLimpieza$'`
- [x] 4. Barrer las entregas huérfanas en `OptimizeStorage`, con recuento y `--dry-run` → `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_BarreEntregasHuerfanas$'`
- [x] 5. Barrer las entregas huérfanas una vez al migrar a schema 15 → `go test ./adapters/secondary/persistence -run '^(TestMigrate15_BarreEntregasHuerfanas|TestSchemaGolden)$'`
- [x] 6. Añadir `cli.IsCommand` como fuente única de comandos conocidos → `go test ./adapters/primary/cli -run '^TestIsCommand_CubreElDespachador$'`
- [x] 7. Comprobar que cada entrada de `rootIndependentCommands` es un comando conocido → `go test ./infrastructure -run '^TestRootIndependentCommandsSonConocidos$'`
- [x] 8. Rechazar un comando desconocido en `main` sin abrir la base → `go test ./tests/integration -run '^TestComandoDesconocidoNoCreaStore$'`
- [x] 9. Evaluar si un store es retirable según (5) y (6) sin modificarlo → `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Evaluacion$'`
- [x] 10. Saltar como «en uso» un store con la base abierta en otro proceso → `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$'`
- [x] 11. Retirar stores pasando por `retiring/`, con fallo de renombrado inyectable y limpieza de restos → `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$'`
- [x] 12. Añadir `mem gc --empty-stores` con lista, confirmación, `--yes` y errores de uso → `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores$'`
- [x] 13. Informar los stores retirables en `mem doctor`, texto y JSON → `go test ./adapters/primary/cli -run '^TestDoctorEmptyStores$'`
- [x] 14. Documentar `--empty-stores` en la ayuda de `mem gc` y en el CHANGELOG → `go run ./infrastructure help gc | grep -q -- --empty-stores && grep -q 'HCD-081' CHANGELOG.md`
- [x] 15. Pasar la regresión completa sin crear stores en el data home real → `n0=$(ls ~/.local/share/gomemory/projects | wc -l) && go vet ./... && go test -race ./... && n1=$(ls ~/.local/share/gomemory/projects | wc -l) && test "$n0" -eq "$n1"`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-06 07:12 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEndSession_RetiraEntregas$'` (salida 1)
      --- FAIL: TestEndSession_RetiraEntregas (0.02s)
          end_session_deliveries_test.go:60: quedan 3 entregas de la sesión cerrada, se esperaban 0
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.335s
      FAIL
- 2026-12-06 07:13 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEndSession_CierraAunqueFalleLaLimpieza$'` (salida 1)
      --- FAIL: TestEndSession_CierraAunqueFalleLaLimpieza (0.03s)
          --- FAIL: TestEndSession_CierraAunqueFalleLaLimpieza/falla_el_borrado (0.02s)
              end_session_deliveries_test.go:122: tras el barrido quedan 3 entregas, se esperaban 0
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.213s
      FAIL
- 2026-12-06 07:13 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEndSession_RetiraEntregas$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.213s
- 2026-12-06 07:13 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEndSession_SesionCerradaNoBorraEntregas$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.195s
- 2026-12-06 07:14 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_BarreEntregasHuerfanas$'` (salida 1)
      --- FAIL: TestOptimizeStorage_BarreEntregasHuerfanas (0.02s)
          orphan_deliveries_test.go:33: dry-run informa 0 entregas huérfanas, se esperaban 6
          orphan_deliveries_test.go:44: optimize informa 0 entregas retiradas, se esperaban 6
          orphan_deliveries_test.go:47: TotalCleaned = 0, debía incluir las entregas
          orphan_deliveries_test.go:50: quedan 6 entregas huérfanas
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.219s
      FAIL
- 2026-12-06 07:14 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_BarreEntregasHuerfanas$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.210s
- 2026-12-06 07:14 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEndSession_CierraAunqueFalleLaLimpieza$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.197s
- 2026-12-06 07:14 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^(TestMigrate15_BarreEntregasHuerfanas|TestSchemaGolden)$'` (salida 1)
      --- FAIL: TestMigrate15_BarreEntregasHuerfanas (0.01s)
          migrate15_test.go:44: user_version = 14, se esperaba al menos 15
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.202s
      FAIL
- 2026-12-06 07:14 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/secondary/persistence -run '^(TestMigrate15_BarreEntregasHuerfanas|TestSchemaGolden)$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.209s
- 2026-12-06 07:16 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestIsCommand_CubreElDespachador$'` (salida 1)
          is_command_test.go:50: IsCommand("rules") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("usage") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("purge") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("compact") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("sanitize") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("optimize") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("gc") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("consolidate") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("get") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("export") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("import") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("uninstall") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("tui") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("help") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("-h") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("--help") = false; el despachador lo atiende
          is_command_test.go:50: IsCommand("code-refresh") = false; el despachador lo atiende
      FAIL
      FAIL	mem/adapters/primary/cli	0.273s
      FAIL
- 2026-12-06 07:16 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/cli -run '^TestIsCommand_CubreElDespachador$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.271s
- 2026-12-06 07:16 -05:00 · tarea 7 · verde · caducada · `go test ./infrastructure -run '^TestRootIndependentCommandsSonConocidos$'` (salida 0)
      ok  	mem/infrastructure	0.192s
- 2026-12-06 07:16 -05:00 · tarea 8 · rojo observado · caducada · `go test ./tests/integration -run '^TestComandoDesconocidoNoCreaStore$'` (salida 1)
      --- FAIL: TestComandoDesconocidoNoCreaStore (0.97s)
          unknown_command_store_test.go:37: el comando inexistente creó 1 store(s) en projects/
      FAIL
      FAIL	mem/tests/integration	1.201s
      FAIL
- 2026-12-06 07:16 -05:00 · tarea 8 · verde · caducada · `go test ./tests/integration -run '^TestComandoDesconocidoNoCreaStore$'` (salida 0)
      ok  	mem/tests/integration	1.191s
- 2026-12-06 07:18 -05:00 · tarea 9 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Evaluacion$'` (salida 1)
      --- FAIL: TestEmptyStores_Evaluacion (0.13s)
          empty_stores_test.go:183: retirables = , se esperaban solo-derivadas,vacio-antiguo,vacio-con-wal
          empty_stores_test.go:199: omitidos = , se esperaban corrupto,sin-base
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.398s
      FAIL
- 2026-12-06 07:18 -05:00 · tarea 11 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$'` (salida 1)
      --- FAIL: TestEmptyStores_Retirada (0.04s)
          empty_stores_test.go:241: retirables = , se esperaban a,b
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.197s
      FAIL
- 2026-12-06 07:18 -05:00 · tarea 10 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$'` (salida 1)
      --- FAIL: TestEmptyStores_EnUso (0.02s)
          empty_stores_test.go:333: retirables = [] (<nil>)
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.180s
      FAIL
- 2026-12-06 07:19 -05:00 · tarea 9 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Evaluacion$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.341s
- 2026-12-06 07:19 -05:00 · tarea 10 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.189s
- 2026-12-06 07:19 -05:00 · tarea 11 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.203s
- 2026-12-06 07:20 -05:00 · tarea 12 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores$'` (salida 1)
      mem/adapters/primary/cli.(*commandFlags).Parse(0x6407ae05b620, {0x6407ae074f60, 0x3, 0x3})
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/presentation.go:66 +0x238
      mem/adapters/primary/cli.ParsePurgeFlags({0x6407ae074f60, 0x3, 0x3}, {0x6407adfe54e8, 0x14})
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/cmd_purge.go:25 +0x1f4
      mem/adapters/primary/cli.ParseGCFlags({0x6407ae05b8f8, 0x1, 0x6407ae05b788?}, {0x6407adfe54e8, 0x14})
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/cmd_gc.go:33 +0x2c0
      mem/adapters/primary/cli.CmdGC(0x6407ae05bb58, {0x6407ae05b8f8, 0x1, 0x1})
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/cmd_gc.go:43 +0xb8
      mem/adapters/primary/cli.TestCmdGCEmptyStores.func3()
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/cmd_gc_empty_stores_test.go:87 +0x3c
      mem/adapters/primary/cli.captureStdout(0x6407ae15d8c8, 0x6407ae05be88)
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/cmd_plan_context_test.go:59 +0x110
      mem/adapters/primary/cli.TestCmdGCEmptyStores(0x6407ae15d8c8)
      	/Users/josegomezj/home/rcw/gomemory/adapters/primary/cli/cmd_gc_empty_stores_test.go:87 +0x4a8
      testing.tRunner(0x6407ae15d8c8, 0x105d46da8)
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/testing/testing.go:2195 +0xc4
      created by testing.(*T).Run in goroutine 1
      	/opt/homebrew/Cellar/go/1.27.4/libexec/src/testing/testing.go:2260 +0x3b8
      FAIL	mem/adapters/primary/cli	0.332s
      FAIL
- 2026-12-06 07:20 -05:00 · tarea 12 · verde · caducada · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.334s
- 2026-12-06 07:21 -05:00 · tarea 13 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestDoctorEmptyStores$'` (salida 1)
                nivel:  ()
                originales: 0.0 MB de 0 MB · 0 refs · escribible: false
                hook de salidas (claude): 
                hook de salidas (codex): 
                hook de salidas (opencode): 
                hook de salidas (agy): 
                own_output: 
                selection: 
                session_delta: 
                external_output: 
                conversation_compaction: 
              Versión y binario:
                binario global: no hay `mem` en el PATH (los proyectos usan su copia)
                copias locales: ninguna
                aviso de versión: desactivado ()
                última consulta: nunca
      FAIL
      FAIL	mem/adapters/primary/cli	0.298s
      FAIL
- 2026-12-06 07:21 -05:00 · tarea 13 · verde · caducada · `go test ./adapters/primary/cli -run '^TestDoctorEmptyStores$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.317s
- 2026-12-06 07:22 -05:00 · tarea 14 · verde · caducada · `go run ./infrastructure help gc | grep -q -- --empty-stores && grep -q 'HCD-081' CHANGELOG.md` (salida 0)
- 2026-12-06 07:22 -05:00 · tarea 15 · falló · caducada · `n0=$(ls ~/.local/share/gomemory/projects | wc -l) && go vet ./... && go test -race ./... && n1=$(ls ~/.local/share/gomemory/projects | wc -l) && test "$n0" -eq "$n1"` (salida 1)
      --- FAIL: TestSQLiteOpen_OnlyThroughSqliteDSN (0.07s)
          sqlite_open_guard_test.go:71: empty_stores.go:151:13: SQLite opens must call sqliteDSN directly
      FAIL
      FAIL	mem/adapters/secondary/persistence	150.608s
      ok  	mem/adapters/secondary/release	1.675s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.303s
      ok  	mem/adapters/secondary/speckit	1.173s
      ok  	mem/adapters/secondary/tokens	1.149s
      ok  	mem/adapters/secondary/usage	1.163s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	125.209s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.713s
      ok  	mem/domain/i18n	1.167s
      ok  	mem/infrastructure	5.545s
      ok  	mem/tests/contract	128.242s
      ok  	mem/tests/integration	185.809s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-06 07:26 -05:00 · tarea 15 · verde · vigente · `n0=$(ls ~/.local/share/gomemory/projects | wc -l) && go vet ./... && go test -race ./... && n1=$(ls ~/.local/share/gomemory/projects | wc -l) && test "$n0" -eq "$n1"` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	(cached)
      ok  	mem/adapters/secondary/persistence	144.483s
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	111.656s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	5.377s
      ok  	mem/tests/contract	115.199s
      ok  	mem/tests/integration	175.545s
      ?   	mem/version	[no test files]
- 2026-12-06 07:31 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEndSession_RetiraEntregas$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.204s
- 2026-12-06 07:31 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEndSession_SesionCerradaNoBorraEntregas$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.166s
- 2026-12-06 07:31 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEndSession_CierraAunqueFalleLaLimpieza$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.184s
- 2026-12-06 07:31 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestOptimizeStorage_BarreEntregasHuerfanas$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.157s
- 2026-12-06 07:31 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/secondary/persistence -run '^(TestMigrate15_BarreEntregasHuerfanas|TestSchemaGolden)$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.170s
- 2026-12-06 07:31 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/cli -run '^TestIsCommand_CubreElDespachador$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.239s
- 2026-12-06 07:31 -05:00 · tarea 7 · verde · vigente · `go test ./infrastructure -run '^TestRootIndependentCommandsSonConocidos$'` (salida 0)
      ok  	mem/infrastructure	0.172s
- 2026-12-06 07:31 -05:00 · tarea 8 · verde · vigente · `go test ./tests/integration -run '^TestComandoDesconocidoNoCreaStore$'` (salida 0)
      ok  	mem/tests/integration	1.146s
- 2026-12-06 07:31 -05:00 · tarea 9 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Evaluacion$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.276s
- 2026-12-06 07:31 -05:00 · tarea 10 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.165s
- 2026-12-06 07:31 -05:00 · tarea 11 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.181s
- 2026-12-06 07:31 -05:00 · tarea 12 · verde · vigente · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.301s
- 2026-12-06 07:31 -05:00 · tarea 13 · verde · vigente · `go test ./adapters/primary/cli -run '^TestDoctorEmptyStores$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.282s
- 2026-12-06 07:31 -05:00 · tarea 14 · verde · vigente · `go run ./infrastructure help gc | grep -q -- --empty-stores && grep -q 'HCD-081' CHANGELOG.md` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión 8135422be862.
