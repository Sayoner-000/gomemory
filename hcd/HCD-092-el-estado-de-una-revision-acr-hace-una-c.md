# El estado de una revisión ACR hace una consulta de re-juicios por hallazgo y excede 2 s en Windows

ID: HCD-092
Tipo: fix
Carril: fast
Motivo: Fallo de CI con causa clara (consultas N+1) y corrección acotada al repositorio de consenso, sin decisiones abiertas

## Intención
Que `review_status` y `mem review show` lean los re-juicios de toda la revisión en una sola consulta, para que el estado de una revisión con 1000 hallazgos quede holgadamente por debajo del límite de 2 s (SC-008), también en los runners Windows del CI.

## Reproducción
El CI de `main` tras fusionar v2.67.0 (run 47914679450, job «Windows (Go y binario del release)») falló en `tests/integration/review_status_perf_test.go`: «el estado con 1000 hallazgos tardó 2.7096053s, el límite es 2s». El mismo test pasó en Windows en los runs del PR, así que el tiempo ronda el límite. Causa: `usecases.BuildReviewStatus` llama a `ReJudgmentsByReviewer` por cada hallazgo, y la implementación SQLite de `ListReJudgments` hace tres consultas por llamada (id interno de la revisión, id del hallazgo y sus re-juicios): 3000 consultas para 1000 hallazgos. `FinalizeReviewWithMetrics` no tiene ese patrón.

Comprobación determinista de la reproducción: `go test ./application/usecases -run '^TestHCD092BuildReviewStatusSinConsultaPorHallazgo$' -count=1` (cuenta las llamadas a `ListReJudgments` de `BuildReviewStatus` sobre el repositorio en memoria; rojo antes del cambio: una por hallazgo).

## Alcance
Incluido: un método nuevo en `ports.ConsensusRepository`, `ListReviewReJudgments(project, reviewID)`, que devuelve los re-juicios de todos los hallazgos de la revisión agrupados por id local del hallazgo; su implementación SQLite en `adapters/secondary/persistence/review.go` con una sola consulta (re-juicios unidos a `consensus_findings`), con la misma redacción de la evidencia que `reJudgmentsForFinding`, y su implementación en el repositorio en memoria de las pruebas; `BuildReviewStatus` usa ese método una vez y deriva el estado por revisor de la ronda vigente con la misma regla que `ReJudgmentsByReviewer`, que pasa a compartir esa regla. Pruebas: el conteo de llamadas en `application/usecases`, la equivalencia del método nuevo con `ListReJudgments` en `adapters/secondary/persistence`, y el test de rendimiento de integración, que además registra los tiempos medidos con `t.Logf`.

Excluido: subir el límite de 2 s o eximir a Windows; cambiar `ListReJudgments` o sus otros llamadores (las herramientas MCP de re-juicio trabajan sobre un hallazgo); índices o cambios de esquema; `FinalizeReviewWithMetrics`, que ya lee en bloque.

Normas aplicables: Constitución §3 (arquitectura hexagonal: el puerto crece, el caso de uso no conoce SQL), §5 (persistencia) y §10 (pruebas); Playbook HCD-CLEAN-03, HCD-TDD-01 y HCD-EVIDENCE-01.

## ¿Qué pasa si no lo hacemos?
El CI de `main` falla de forma intermitente en Windows y tapa fallos reales; y `review_status` con revisiones grandes es lento en máquinas con disco lento, que es lo que SC-008 quiere evitar.

## Alternativa más barata
Subir el límite o saltar el test en Windows: una línea, pero oculta un N+1 real en vez de corregirlo y deja de proteger SC-008. Descartada.

## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->

## Checklist
- [x] 1. La reproducción ya no falla → `go test ./application/usecases -run '^TestHCD092BuildReviewStatusSinConsultaPorHallazgo$' -count=1`
- [x] 2. Implementar `ListReviewReJudgments` en SQLite con una consulta y la misma redacción que `ListReJudgments` → `go test ./adapters/secondary/persistence -run '^TestHCD092ListReviewReJudgmentsEquivale$' -count=1`
- [x] 3. Registrar los tiempos del test de rendimiento y comprobar el límite → `go test ./tests/integration -run '^TestReviewStatusYFinalizeConMilHallazgos$' -count=1 -v`
- [x] 4. Pasar la regresión completa → `go build ./... && go vet ./... && go test -race ./... -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 16:17 -05:00 · tarea 1 · rojo observado · caducada · `go test ./application/usecases -run '^TestHCD092BuildReviewStatusSinConsultaPorHallazgo$' -count=1` (salida 1)
      --- FAIL: TestHCD092BuildReviewStatusSinConsultaPorHallazgo (0.00s)
          review_status_hcd092_test.go:47: BuildReviewStatus leyó los re-juicios hallazgo a hallazgo: 50 lecturas para 50 hallazgos
      FAIL
      FAIL	mem/application/usecases	0.300s
      FAIL
- 2026-12-07 16:17 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestHCD092ListReviewReJudgmentsEquivale$' -count=1` (salida 1)
      --- FAIL: TestHCD092ListReviewReJudgmentsEquivale (0.01s)
          review_hcd092_test.go:32: hallazgos con re-juicios = 0 (map[]), want 2
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.191s
      FAIL
- 2026-12-07 16:17 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestHCD092ListReviewReJudgmentsEquivale$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.572s
- 2026-12-07 16:18 -05:00 · tarea 1 · verde · caducada · `go test ./application/usecases -run '^TestHCD092BuildReviewStatusSinConsultaPorHallazgo$' -count=1` (salida 0)
      ok  	mem/application/usecases	0.216s
- 2026-12-07 16:18 -05:00 · tarea 3 · verde · vigente · `go test ./tests/integration -run '^TestReviewStatusYFinalizeConMilHallazgos$' -count=1 -v` (salida 0)
      === RUN   TestReviewStatusYFinalizeConMilHallazgos
          review_status_perf_test.go:76: estado con 1000 hallazgos: 3.168709ms
          review_status_perf_test.go:86: finalización con 1000 hallazgos: 1.757667ms
      --- PASS: TestReviewStatusYFinalizeConMilHallazgos (0.07s)
      PASS
      ok  	mem/tests/integration	0.328s
- 2026-12-07 16:18 -05:00 · tarea 4 · verde · vigente · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	7.678s
      ok  	mem/adapters/secondary/hostbind	2.038s
      ok  	mem/adapters/secondary/i18n	1.453s
      ok  	mem/adapters/secondary/launcher	2.143s
      ok  	mem/adapters/secondary/persistence	160.200s
      ok  	mem/adapters/secondary/release	1.667s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.322s
      ok  	mem/adapters/secondary/speckit	1.175s
      ok  	mem/adapters/secondary/tokens	1.188s
      ok  	mem/adapters/secondary/usage	1.167s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	156.347s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.681s
      ok  	mem/domain/i18n	1.162s
      ok  	mem/infrastructure	11.283s
      ok  	mem/tests/contract	137.985s
      ok  	mem/tests/integration	194.960s
      ?   	mem/version	[no test files]
- 2026-12-07 16:22 -05:00 · tarea 1 · verde · vigente · `go test ./application/usecases -run '^TestHCD092BuildReviewStatusSinConsultaPorHallazgo$' -count=1` (salida 0)
      ok  	mem/application/usecases	0.169s
- 2026-12-07 16:22 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestHCD092ListReviewReJudgmentsEquivale$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.308s

## Siguiente
Cerrada con aprobación sobre la revisión 18ceffd788a0.
