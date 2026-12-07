# mem doctor borra originales al comprobar si el almacén es escribible

ID: HCD-086
Tipo: fix
Carril: fast
Motivo: Fix con reproducción clara y una sola decisión de diseño evidente (sonda de escritura que se revierte); sin decisiones interdependientes

## Intención
Que `mem doctor`, también el diagnóstico que precede a `--fix`, compruebe si el almacén de originales admite escritura sin borrar ni expulsar ningún original. Purgar queda solo para las acciones explícitas: `mem pack purge`, el paso confirmado de `mem doctor --fix` y la purga que ya hace `Put` al guardar.

Origen: memoria 1491 (2026-11-02), nunca llevada a una unidad. `mem hcd history --file adapters/primary/cli/cmd_doctor_compression.go` no tiene fichas; ninguna unidad anterior decidió que el diagnóstico purgara.

## Reproducción
`buildDoctorCompression` (`adapters/primary/cli/cmd_doctor_compression.go:128-131`) llama a `OriginalStore.Purge` para saber si el almacén es escribible. `Purge` (`adapters/secondary/persistence/compression_originals.go:169-209`) borra los originales caducados y, si el almacén supera el tope, expulsa por LRU originales vigentes. `collectDoctorState` llama a `buildDoctorCompression`, así que pasa en `mem doctor`, en `mem doctor --json` y en el diagnóstico de `mem doctor --fix` antes de cualquier confirmación. Para verlo con datos sintéticos: con un `OriginalStoreRepository` real sobre una base temporal, guardar un original, avanzar el reloj más allá de su caducidad y ejecutar `buildDoctorCompression`. Después, `Usage` devuelve 0 refs: el diagnóstico borró el original. Con un tope menor que lo guardado, también desaparece un original vigente.

## Alcance
Incluido: (1) el puerto `ports.OriginalStoreRepository` gana `CheckWritable(ctx) error`, que comprueba si se puede escribir sin cambiar ninguna fila; (2) `OriginalStoreRepository` lo implementa con una transacción que ejecuta una escritura sin efecto sobre `compression_originals` (por ejemplo `DELETE … WHERE 0`, que exige el bloqueo de escritura) y siempre se revierte; una base de solo lectura o bloqueada devuelve error; (3) `buildDoctorCompression` usa `CheckWritable` en vez de `Purge`, y `store_writable` y el problema de «nivel max con almacén no escribible» mantienen su significado; (4) los dobles de prueba que implementan el puerto (`storeDoctor`, `memStore`, `hcd001Store`) ganan el método; (5) pruebas: el diagnóstico conserva originales caducados y por encima del tope, la sonda acepta una base escribible y rechaza una abierta en solo lectura sin cambiar filas, y el doctor marca no escribible cuando la sonda falla; (6) CHANGELOG y la sección de compresión de `mem doctor` en el manual.

Excluido: (1) el paso «mem pack purge» de `mem doctor --fix`, que la persona confirma y solo aparece con el almacén al 90 %; (2) la purga dentro de `Put` y `mem pack purge`; (3) cambiar el TTL, el tope o la política LRU; (4) otras escrituras de `mem doctor` (revisadas: los archivos `cmd_doctor*.go` sin pruebas no tienen otra llamada a `Purge`, borrado ni escritura); (5) la clave `store_writable` de `--json`, que no cambia de nombre ni de tipo; (6) commit y release.

Normas: Constitución §3 (el puerto en `application/ports`), §5 (transacción que se revierte), §10 y §18; Playbook HCD-DEF-01, HCD-TASK-01, HCD-TDD-01 y HCD-CLEAN-03.

## ¿Qué pasa si no lo hacemos?
Cada `mem doctor` borra originales caducados y, con el almacén lleno, también vigentes. Una referencia `ref=` que el agente podría recuperar deja de existir por ejecutar un diagnóstico, y `mem doctor --fix` muestra el almacén ya purgado antes de proponer la purga. Un diagnóstico que cambia lo que diagnostica tampoco puede repetirse para comparar.

## Alternativa más barata
Quitar la comprobación y dar el almacén por escribible si `Usage` responde. Es más barato, pero una lectura que funciona no prueba que se pueda escribir, y el problema «nivel max con almacén no escribible» dejaría de detectarse. Otra opción es documentar que el doctor purga, pero eso no evita perder originales vigentes.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla: el diagnóstico conserva los originales caducados y los que superan el tope → `go test ./adapters/primary/cli -run '^TestDoctorCompression_NoBorraOriginales$' -count=1`
- [x] 2. Añadir `CheckWritable` al almacén de originales, sin cambiar filas y con error en solo lectura → `go test ./adapters/secondary/persistence -run '^TestOriginalStore_CheckWritable$' -count=1`
- [x] 3. Marcar el almacén como no escribible en el doctor cuando falla la sonda → `go test ./adapters/primary/cli -run '^TestDoctorCompression$' -count=1`
- [x] 4. Documentar el cambio en CHANGELOG y en el manual → `grep -q 'HCD-086' CHANGELOG.md && grep -q 'sin borrar' docs/MANUAL.md`
- [x] 5. Pasar la regresión completa → `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/secondary/persistence ./adapters/primary/cli -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 09:44 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestDoctorCompression_NoBorraOriginales$' -count=1` (salida 1)
      --- FAIL: TestDoctorCompression_NoBorraOriginales (0.10s)
          cmd_doctor_compression_test.go:67: el diagnóstico borró originales: quedan 0 de 4
      FAIL
      FAIL	mem/adapters/primary/cli	0.524s
      FAIL
- 2026-12-07 09:44 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestOriginalStore_CheckWritable$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/compression_originals_writable_test.go:27:18: store.CheckWritable undefined (type *OriginalStoreRepository has no field or method CheckWritable)
      adapters/secondary/persistence/compression_originals_writable_test.go:40:20: roStore.CheckWritable undefined (type *OriginalStoreRepository has no field or method CheckWritable)
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-07 09:44 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestDoctorCompression$' -count=1` (salida 1)
      ido session_delta:deduplicación de contexto y búsquedas en nivel max; full evita el delta; se reinicia tras compactación] Tuning:[] Problems:[nivel max con el almacén de originales no escribible: toda compresión degradará a structural almacén de originales al 90 % del tope: ejecuta mem pack purge o sube compression_originals_max_mb] Coverage:[{Scope:{Agent:claude Version: Mode: ContentClass:own_output} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:claude Version: Mode: ContentClass:external_output} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:claude Version: Mode: ContentClass:history} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:claude Version: Mode: ContentClass:outbound_request} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:codex Version: Mode: ContentClass:own_output} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:codex Version: Mode: ContentClass:external_output} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:codex Version: Mode: ContentClass:history} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:codex Version: Mode: ContentClass:outbound_request} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:opencode Version: Mode: ContentClass:own_output} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:opencode Version: Mode: ContentClass:external_output} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:opencode Version: Mode: ContentClass:history} Mechanism: Status:unverified Reason:no matching consumption evidence} {Scope:{Agent:opencode Version: Mode: ContentClass:outbound_request} Mechanism: Status:unverified Reason:no matching consumption evidence}]}
      FAIL
      FAIL	mem/adapters/primary/cli	0.318s
      FAIL
- 2026-12-07 09:45 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run '^TestDoctorCompression_NoBorraOriginales$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.384s
- 2026-12-07 09:45 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestOriginalStore_CheckWritable$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.221s
- 2026-12-07 09:45 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run '^TestDoctorCompression$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.326s
- 2026-12-07 09:45 -05:00 · tarea 4 · rojo observado · caducada · `grep -q 'HCD-086' CHANGELOG.md && grep -q 'sin borrar' docs/MANUAL.md` (salida 1)
- 2026-12-07 09:45 -05:00 · tarea 4 · verde · vigente · `grep -q 'HCD-086' CHANGELOG.md && grep -q 'sin borrar' docs/MANUAL.md` (salida 0)
- 2026-12-07 09:45 -05:00 · tarea 5 · verde · vigente · `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/secondary/persistence ./adapters/primary/cli -count=1` (salida 0)
      ok  	mem/adapters/secondary/i18n	0.145s
      ok  	mem/adapters/secondary/launcher	0.533s
      ok  	mem/adapters/secondary/persistence	28.191s
      ok  	mem/adapters/secondary/release	0.555s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.175s
      ok  	mem/adapters/secondary/speckit	0.249s
      ok  	mem/adapters/secondary/tokens	0.130s
      ok  	mem/adapters/secondary/usage	0.125s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	31.185s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.268s
      ok  	mem/domain/i18n	0.109s
      ok  	mem/infrastructure	1.341s
      ok  	mem/tests/contract	83.810s
      ok  	mem/tests/integration	40.751s
      ?   	mem/version	[no test files]
      ok  	mem/adapters/secondary/persistence	143.272s
      ok  	mem/adapters/primary/cli	69.683s
- 2026-12-07 09:49 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run '^TestDoctorCompression_NoBorraOriginales$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.440s
- 2026-12-07 09:49 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestOriginalStore_CheckWritable$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.182s
- 2026-12-07 09:49 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run '^TestDoctorCompression$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.355s

## Siguiente
Cerrada con aprobación sobre la revisión 8b612408ed13.
