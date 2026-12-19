# Atomicidad en CreateReview y eliminar globales mutables y casts en Container

ID: HCD-113
Tipo: technical
Carril: fast
Motivo: Refactor técnico acotado sin cambio de comportamiento ni decisiones abiertas

## Intención
Envolver ReviewRepository.CreateReview y writeInherited en una sola transacción SQLite; reemplazar los singletons globales persistence.SetDedupWindowDays y SetSynapseEnabled por opciones explícitas del constructor; eliminar el cast de vuelta a *persistence.SessionRepository en infrastructure/container.go y los type assertions implícitos en application/usecases/build_context.go.


## Alcance
Incluido: atomicidad transaccional en `adapters/secondary/persistence/review_repo.go` (`CreateReview` + `writeInherited`), eliminación del estado global mutable de `adapters/secondary/persistence/memory.go` (`dedupWindowDays` / `synapseEnabled`) en la ruta del contenedor, eliminación del cast concreto en `infrastructure/container.go` (`NewSessionRepository`) y explicitar los puertos de listado en `application/usecases/build_context.go`.
- `adapters/secondary/persistence/review_repo.go`: ejecutar `INSERT INTO reviews` y los `INSERT OR REPLACE INTO review_inherited` dentro de una única transacción con `rollback` seguro y `LastInsertId()`/`RETURNING id`.
- `adapters/secondary/persistence/memory.go`, `adapters/secondary/persistence/repositories.go` e `infrastructure/container.go`: configurar `DedupWindowDays` y `SynapseEnabled` por instancia de `MemoryRepository` (`MemoryOptions`) en lugar de mutar variables globales de paquete desde `NewContainer`.
- `adapters/secondary/persistence/repositories.go` e `infrastructure/container.go`: devolver `*SessionRepository` desde `NewSessionRepository` para encadenar `.WithConversation(conversation)` sin type assertion `.(*persistence.SessionRepository)`.
- `application/usecases/build_context.go` e `infrastructure/container.go`: exponer los puertos explícitos `SummaryLister` (`ports.ContextMemorySummaryLister`) y `FullLister` (`ports.MemoryFullLister`) en `Builder` y cablearlos desde el composition root.
- Normas aplicables: Constitución (`521cfe46f409`) §3 (arquitectura hexagonal), §4 (sin acceso global mutable), §5 (transacciones atómicas con rollback seguro), §10 (pruebas deterministas) y §21 (contratos explícitos); Playbook (`fd576035ef3f`) `HCD-CLEAN-03`, `HCD-SOLID-ISP`, `HCD-SOLID-DIP` y `HCD-EVIDENCE-01`.

Excluido: cambios de esquema SQLite, cambios en el formato de salida de `get_context`, descomposición de `cmd_hook.go`, `clikit.Deps` o `tui.go` (cubiertos por HCD-114, HCD-115 y HCD-116).

## ¿Qué pasa si no lo hacemos?
Un fallo a mitad de `writeInherited` deja una revisión creada parcialmente en `reviews` sin sus hallazgos heredados; los singletons `dedupWindowDays` y `synapseEnabled` permiten que dos contenedores en el mismo proceso (o pruebas concurrentes) se pisen la configuración silenciosamente; y el cast `.(*persistence.SessionRepository)` más las type assertions en `Builder.build` ocultan los contratos reales detrás de fallos en tiempo de ejecución o fallbacks silenciosos.

## Alternativa más barata
Corregir solo la transacción de `CreateReview` y dejar los globales de `persistence` y los casts como deuda. Es marginalmente más barata, pero los cuatro cambios tocan solo 4 archivos ya identificados, tienen blast radius acotado y eliminan de una vez todo el estado global y las fugas de tipo del composition root.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Envolver `ReviewRepository.CreateReview` y `writeInherited` en una transacción SQLite única en `adapters/secondary/persistence/review_repo.go` y cubrir rollback atómico en prueba → `go test ./adapters/secondary/persistence -run 'TestCreateReview'`
- [x] 2. Pasar `DedupWindowDays` y `SynapseEnabled` por instancia en `MemoryRepository` (`adapters/secondary/persistence/memory.go`, `adapters/secondary/persistence/repositories.go`) y retirar los setters globales de `infrastructure/container.go` → `go test ./adapters/secondary/persistence -run 'Test.*Synapse|Test.*Dedup|Test.*Identidad'`
- [x] 3. Devolver `*SessionRepository` desde `NewSessionRepository` (`adapters/secondary/persistence/repositories.go`) y eliminar el cast concreto en `infrastructure/container.go` → `go test ./infrastructure ./adapters/secondary/persistence -run 'Test.*Session|Test.*Conversation|TestContainer'`
- [x] 4. Declarar `SummaryLister` y `FullLister` en `Builder` (`application/usecases/build_context.go`) y cablearlos desde `infrastructure/container.go` → `go test ./application/usecases -run 'TestBuildContext'`
- [x] 5. Verificar regresión completa y análisis estático en los paquetes afectados → `go vet ./... && go test ./adapters/secondary/persistence ./application/usecases ./infrastructure`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 16:18 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run 'TestCreateReview'` (salida 1)
      --- FAIL: TestCreateReview_AtomicRollbackOnInheritedError (0.03s)
          review_inheritance_test.go:115: CreateReview no fue atómico: quedó una fila huérfana en reviews (&{ID:acr_atomic Project:proj Target:{Type:commit Revision:abc123 Scope:[domain/rules.go] CreatedAt:2026-12-19 16:18:58 -0500 -05 digest:digest-atomic} CurrentTargetDigest:digest-atomic MaxFixRounds:0 AutoFixSeverities:[] FixAuthorized:false ReviewerA:/ ReviewerB:/ IndependenceLevel: IndependenceReason: Round:0 Status:awaiting_reviewers Verdict: CreatedAt:2026-12-19 16:18:58 -0500 -05 UpdatedAt:2026-12-19 16:18:58 -0500 -05 SinceReviewID:acr_prev DeltaScope:[] DeltaSource: Inherited:[]})
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.367s
      FAIL
- 2026-12-19 16:19 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/persistence -run 'TestCreateReview'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.303s
- 2026-12-19 16:20 -05:00 · tarea 2 · falló · caducada · `go test ./adapters/secondary/persistence -run 'Test.*Synapse|Test.*Dedup|Test.*Identidad|TestMemoryRepository_Options'` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/memory_dedup_internal_test.go:25:104: not enough arguments in call to findDuplicateTx
      	have (*sql.Tx, *domain.Memory, string, string)
      	want (*sql.Tx, *domain.Memory, string, string, int)
      adapters/secondary/persistence/memory_synapse_test.go:92:2: undefined: SetSynapseEnabled
      adapters/secondary/persistence/memory_synapse_test.go:93:21: undefined: SetSynapseEnabled
      adapters/secondary/persistence/memory_synapse_test.go:128:2: undefined: SetSynapseEnabled
      adapters/secondary/persistence/memory_synapse_test.go:129:21: undefined: SetSynapseEnabled
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-19 16:20 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run 'Test.*Synapse|Test.*Dedup|Test.*Identidad|TestMemoryRepository_Options'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.668s
- 2026-12-19 16:20 -05:00 · tarea 3 · falló · caducada · `go test ./infrastructure ./adapters/secondary/persistence -run 'Test.*Session|Test.*Conversation|TestContainer'` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/delivery_conversation_test.go:24:16: invalid operation: NewSessionRepository(db) (value of type *SessionRepository) is not an interface
      adapters/secondary/persistence/session_conversation_test.go:19:7: invalid operation: NewSessionRepository(db) (value of type *SessionRepository) is not an interface
      adapters/secondary/persistence/session_conversation_test.go:20:7: invalid operation: NewSessionRepository(db) (value of type *SessionRepository) is not an interface
      ok  	mem/infrastructure	0.720s
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-19 16:21 -05:00 · tarea 3 · verde · caducada · `go test ./infrastructure ./adapters/secondary/persistence -run 'Test.*Session|Test.*Conversation|TestContainer'` (salida 0)
      ok  	mem/infrastructure	(cached)
      ok  	mem/adapters/secondary/persistence	0.805s
- 2026-12-19 16:22 -05:00 · tarea 4 · verde · caducada · `go test ./application/usecases -run 'TestBuildContext'` (salida 0)
      ok  	mem/application/usecases	0.687s
- 2026-12-19 16:22 -05:00 · tarea 5 · falló · caducada · `go vet ./... && go test ./adapters/secondary/persistence ./application/usecases ./infrastructure` (salida 1)
      # mem/adapters/primary/cli
      # [mem/adapters/primary/cli]
      vet: adapters/primary/cli/cmd_mcp_session_summary_test.go:69:21: invalid operation: sessRepo (variable of type *persistence.SessionRepository) is not an interface
      # mem/infrastructure
      # [mem/infrastructure]
      vet: infrastructure/container.go:255:24: invalid operation: memRepo (variable of type *persistence.MemoryRepository) is not an interface
- 2026-12-19 16:23 -05:00 · tarea 5 · falló · caducada · `go vet ./... && go test ./adapters/secondary/persistence ./application/usecases ./infrastructure` (salida 1)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
              --- FAIL: TestHCD059ContextEquivalence/Relaciones/budget0/indextrue (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
              --- FAIL: TestHCD059ContextEquivalence/Relaciones/budget12000/indexfalse (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
              --- FAIL: TestHCD059ContextEquivalence/Relaciones/budget12000/indextrue (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
          --- FAIL: TestHCD059ContextEquivalence/Anclas (0.04s)
              --- FAIL: TestHCD059ContextEquivalence/Anclas/budget0/indexfalse (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
              --- FAIL: TestHCD059ContextEquivalence/Anclas/budget0/indextrue (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
              --- FAIL: TestHCD059ContextEquivalence/Anclas/budget12000/indexfalse (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
              --- FAIL: TestHCD059ContextEquivalence/Anclas/budget12000/indextrue (0.00s)
                  hcd059_context_test.go:79: summary calls=0 full calls=0
      FAIL
      FAIL	mem/application/usecases	81.877s
      ok  	mem/infrastructure	1.613s
      FAIL
- 2026-12-19 16:24 -05:00 · tarea 5 · verde · vigente · `go vet ./... && go test ./adapters/secondary/persistence ./application/usecases ./infrastructure` (salida 0)
      ok  	mem/adapters/secondary/persistence	(cached)
      ok  	mem/application/usecases	82.651s
      ok  	mem/infrastructure	(cached)
- 2026-12-19 16:26 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/persistence -run 'TestCreateReview'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.339s
- 2026-12-19 16:26 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run 'Test.*Synapse|Test.*Dedup|Test.*Identidad|TestMemoryRepository_Options'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.541s
- 2026-12-19 16:26 -05:00 · tarea 3 · verde · vigente · `go test ./infrastructure ./adapters/secondary/persistence -run 'Test.*Session|Test.*Conversation|TestContainer'` (salida 0)
      ok  	mem/infrastructure	0.633s
      ok  	mem/adapters/secondary/persistence	0.792s
- 2026-12-19 16:26 -05:00 · tarea 4 · verde · vigente · `go test ./application/usecases -run 'TestBuildContext'` (salida 0)
      ok  	mem/application/usecases	0.472s

## Siguiente
Cerrada con aprobación sobre la revisión f8108b80395e.
