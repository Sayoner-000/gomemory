# Informe ACR + ADM del proyecto — HCD-091 / v2.67.0 publicada

Fecha: 2026-12-07. Target auditado: `9fa6e9a2d9375034fbb656db2f5c65d603edf86f` (rama `bugfix/HCD-091-avisos-de-rama-hcd-falso-cambio-pendient`), árbol limpio, digest `227808628a37b79deac97506635667a3df5ce00ce46cad8a674a4ce258232da7`. Alcance: revisión de seguimiento del informe [HCD-089](2026-12-07-acr-adm-project-hcd089.md), con delta de 24 archivos entre `7c556fa` y HEAD: HCD-090 (cierre del HIGH de inyección en consejos git), HCD-091 (renombrados bajo `hcd/` sin falso `Dirty` y aviso de rama por rama), changelog, docs, version y los informes de auditoría. Estado del despliegue: `main` en `33a6027` con tag y release `v2.67.0` publicados (seis assets subidos a las 20:47 UTC); HCD-091 aún no está fusionada. ACR: `acr_34d30cfb-5405-42d7-be7e-cbc189644ecb`, enlazada a `acr_f6098bc0-d609-4317-b16c-6d3da82ef258`. La auditoría no modificó código de producción ni hizo commits.

## 1. Resumen de salud del código

**Lenguajes / tecnologías detectadas:** producción en Go 1.27 con SQLite/FTS5, MCP y TUI; plugin de OpenCode e instalador en TypeScript/Node; scripts en shell; CI en YAML. Go de prueba, `testdata/`, `specs/`, `docs/`, `hcd/` y `evidence/` no se atribuyen a producción.

**Nivel de riesgo general: BAJO**, con dos incidencias de fiabilidad de CI pendientes. El hallazgo HIGH que había escalado la revisión anterior está cerrado y verificado por los dos revisores de forma independiente; no hay fugas de PII o credenciales reproducidas ni pérdida de datos. Lo que queda no afecta al código publicado: un test de rendimiento que excede su umbral en el runner de Windows y un test con `-race` que falló una vez y no se reprodujo de forma aislada.

**Evaluación breve:** el delta cierra bien la deuda de seguridad. `shellQuote`, `IsSafeBranchName`, `validSlug`, `markdownSafeTitle` y el encadenamiento de `git switch -c` convierten los consejos de Git en comandos seguros incluso con títulos editados a mano; los canarios los ejecutan con un `git` falso en `sh`, `bash` y `zsh -o rcquotes`. HCD-091 ataca los dos defectos bajos que la auditoría anterior dejó como sospechosos: el falso `Dirty` en renombrados bajo `hcd/` y la deduplicación del aviso por clave fija. Las suites locales y el detector de carreras pasan en el código auditado, salvo el caso intermitente descrito en H-02. El punto débil está fuera del delta: la fiabilidad de los umbrales de prueba en CI, sobre todo en Windows.

**Resultado:** 2 hallazgos nuevos (**0 críticos, 0 altos, 1 medio, 1 bajo**): 1 CONFIRMADO en CI y 1 SOSPECHOSO. ACR: **0 CONFIRMED, 0 SUSPECT, 0 contradicciones, 0 INFO**, con re-adjudicación de `C-001` como **RESOLVED** por A y B. Sin correcciones ni rondas de rejuicio: la petición fue de solo análisis.

### Método ACR y alcance

Revisión de seguimiento `acr_34d30cfb-5405-42d7-be7e-cbc189644ecb`, congelada sobre el mismo digest para ambos revisores. Octopus autorizó las dos unidades (`review`, `read_only`, contextos aislados, 16 000 tokens de contexto y 1 000 de salida por revisor). Los dos revisores recibieron el mismo contrato, el delta de 24 archivos y los tres hallazgos heredados, sin ver los resultados del otro. Independencia efectiva **degraded / same-model**, registrada en el ledger. Una ronda inicial, cero rondas de corrección.

- **Revisor A:** sin hallazgos. Re-adjudicó `C-001` como **RESOLVED**: `shellQuote` (domain/hcd_branch.go:150-152) se aplica en `git switch -c`, `git commit -m` y `git push`; la lista blanca de ramas descarta nombres no aptos; el switch fallido corta la cadena antes del commit. Reprodujo los canarios HCD-090 en `sh`, `bash` y `zsh -o rcquotes` sin marcador `PWNED`.
- **Revisor B:** sin hallazgos. Misma re-adjudicación **RESOLVED**, con evidencia adicional: `markdownSafeTitle` censura el título y mantiene el comando en un solo fragmento Markdown; HCD-091 comprueba que renombrar fichas bajo `hcd/` no marca `Dirty` y que el aviso de rama se emite una vez por rama por sesión, sin guardar el nombre de la rama en el estado.
- **Heredados 452, 453 y 454:** archivos cambiados en el delta, pero ningún revisor los reportó de nuevo; el ledger los da por asentados. La evidencia de B indica que 453 y 454 quedaron corregidos en HCD-091 y que 452 quedó cubierto por el paso de los avisos por `ProtectHCDField`. No se re-adjudican aquí.
- **Heredados 448 y 450** de informes anteriores: archivos sin cambios, siguen asentados como SUSPECT.

**Resultado formal del ledger: APPROVED.** El HIGH que había provocado el `ESCALATED` anterior está resuelto; el veredicto no autoriza commit, push, merge, despliegue ni publicación.

### Linaje de cierres

| Hallazgo | Estado en `9fa6e9a` | Evidencia |
|---|---|---|
| C-001 (HIGH, CONFIRMED en `acr_f6098bc0`): inyección en consejos git | **RESOLVED** por A y B | `domain/hcd_branch.go:100-107,150-169`; canarios `TestHCD090ShellCanary` y `domain/hcd090_branch_test.go` |
| 452 (MEDIUM, SUSPECT): avisos sin redacción | Asentado; corregido en el código actual | `markdownSafeTitle` y `protectedBranchLabel` pasan campos por `ProtectHCDField` |
| 453 (LOW, SUSPECT): falso `Dirty` en renombrados `hcd/` | Asentado; corregido en HCD-091 | `workspace_hcd091_test.go`, evidencia del revisor B |
| 454 (LOW, SUSPECT): aviso deduplicado por clave fija | Asentado; corregido en HCD-091 | `hook_expand_hcd091_test.go`, evidencia del revisor B |
| 448/450 (FTS5 sin fusión; `ctx` del historial) | Abiertos, sin cambios en el delta | `search_index_reconcile.go`, `history_query.go` |

### Cobertura y validación

| Comprobación | Resultado |
|---|---|
| `go build ./...`, `go vet ./...`, `go mod verify`, `git diff --check` | Pasa |
| `go test ./...` | Pasa; 38 paquetes. Contrato 112,0 s, casos de uso 64,5 s, integración 54,9 s, persistencia 26,7 s, CLI 33,4 s |
| `go test -race ./domain/... ./application/... ./adapters/secondary/persistence/... ./adapters/secondary/hcdfiles/... ./adapters/primary/cli/...` | Falla una vez en `TestCmdSocratica/execute with a fake agent`; ver H-02. El resto de paquetes pasa |
| `go test -race ./adapters/primary/cli/socratica -run TestCmdSocratica -count=3` | Pasa 3/3: no se reproduce de forma aislada |
| `node --test infrastructure/plugin/opencode/gomemory.test.mjs` | Pasa 68/68 |
| `npm --prefix installer run typecheck` y `npm --prefix installer test` | Pasa; instalador 24/24 |
| `bash -n` sobre `scripts/*.sh` | Pasa |
| CI PR #11 (`47912521671`, `47912506336`, `47912438817`) | Pasa; Linux 10 min, Windows 5 min, plugin 20 s |
| CI tras el merge en `main` (`47914679450`) | **Falla** en Windows: `TestReviewStatusYFinalizeConMilHallazgos`, 2,71 s frente a 2 s; ver H-01 |
| CI del tag `v2.67.0` (`47914731903`) | Pasa; release con seis assets publicados |
| CI de HCD-091 (`47918485782` / `47918515762`) | Una pasa, otra en curso al cerrar el informe |
| Grafo de código (`codegraph_explore`) | Usado para el flujo de consejos git, `BuildReviewStatus` y el test de socrática |
| Escaneo de secretos | Sin credenciales reales; coincidencias previas eran fixtures sintéticos (`ghp_FAKE…`) |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | No disponibles en el host; no instalados. `govulncheck` corre en el release |
| CVE actuales, Windows real interactivo, agentes remotos, cobertura combinada local | No ejecutados |

## 2. Hallazgos y fugas detectadas

| ID | Severidad | Estado | Problema |
|---|---|---|---|
| H-01 | Media | **CONFIRMADO** en CI | `BuildReviewStatus` consulta re-juicios por hallazgo y rompe el umbral de 2 s en Windows |
| H-02 | Baja | SOSPECHOSO | Test de socrática con `-race` falló una vez bajo carga y pasa de forma aislada |

### H-01: N+1 en `BuildReviewStatus` rompe el test de rendimiento en Windows

- **Categoría:** Performance / fiabilidad de CI.
- **Severidad:** Media. No corrompe datos ni expone secretos, pero deja a `main` con un check rojo y hace que `mem review show`/`status` puedan superar el presupuesto de 2 s con revisiones grandes.
- **Estado:** **CONFIRMADO** por salida de CI sobre `33a6027`; no reproducido en el host por falta del runner Windows.
- **Ubicación:** `application/usecases/review_status.go:91-95` (`BuildReviewStatus` → `ReJudgmentsByReviewer` dentro del bucle de hallazgos); canario `tests/integration/review_status_perf_test.go:64-83`.
- **Ruta de alcance:** `mem review status` / `mem review show` y tool MCP `review_status` → `BuildReviewStatus` → una consulta de re-juicios por cada hallazgo → con 1 000 hallazgos, 1 000 consultas secuenciales.
- **Análisis de vulnerabilidad:** el test SC-008 fija 2 s para 1 000 hallazgos. En Linux pasa; en Windows el run de `main` tardó 2,7096053 s y falló. El coste crece de forma lineal con el número de hallazgos porque `ReJudgmentsByReviewer` se llama dentro del bucle. El meme de este proyecto ya recoge inestabilidad intermitente de CI en Windows por procesos en segundo plano, pero aquí la causa directa es el patrón N+1 y un umbral ajustado al runner.
- **Evidencia:** `gh run view 47914679450 --log-failed` → `review_status_perf_test.go:74: el estado con 1000 hallazgos tardó 2.7096053s, el límite es 2s`; `FAIL mem/tests/integration 188.184s`. El run del tag sobre el mismo código (`47914731903`) y los tres runs del PR pasaron, lo que apunta a sensibilidad del runner más que a una regresión funcional.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** traer todos los re-juicios de la ronda vigente en una sola consulta y agruparlos en memoria por `consensus_local_id`, en lugar de consultar por hallazgo:

  ```go
  rejudgments, err := consensus.ListReJudgmentsByRound(project, review.ID, review.Round)
  if err != nil {
      return nil, fmt.Errorf("listar re-juicios: %w", err)
  }
  for _, finding := range findings {
      byReviewer := rejudgments[finding.ConsensusLocalID]
      // ... mismo cálculo de Vigente y contadores ...
  }
  ```

  Si el puerto no ofrece esa consulta, el parche mínimo alternativo es sustituir el `t.Errorf` por un umbral por plataforma, pero eso ocultaría el N+1 en vez de corregirlo.
- **Validación del cierre:** ejecutar `TestReviewStatusYFinalizeConMilHallazgos` con `-count=3` en el job de Windows y exigir tres éxitos por debajo de 2 s; añadir un test de puerto que compruebe una sola llamada de consulta de re-juicios para 1 000 hallazgos.

### H-02: test de socrática con `-race` falló bajo carga, no aislado

- **Categoría:** Concurrencia / estabilidad de pruebas.
- **Severidad:** Baja. Afecta a la confianza del check, no al comportamiento de producción: el fallo es una condición de carrera en la sincronización del test con el agente falso.
- **Estado:** SOSPECHOSO. Reproducido una vez en la ejecución completa de `-race`; no reproducido en tres ejecuciones aisladas.
- **Ubicación:** `adapters/primary/cli/socratica/cmd_socratica_test.go:252-279`, subtest «execute with a fake agent»; comprobación en `:264-267`.
- **Ruta de alcance:** `go test -race ./adapters/primary/cli/...` → `TestCmdSocratica` → goroutine con `e.run(...)` → el agente falso escribe `started` → el test lee el flujo con `e.flow("codex")` → `DispatchAck` todavía no visible.
- **Análisis de vulnerabilidad:** el test espera a que aparezca el fichero `started` y acto seguido lee la fila; el ack se escribe en otra transacción. Bajo carga, la lectura puede ganar la carrera aunque el valor final sea correcto; el mensaje muestra `DispatchAck:true` en el struct impreso pero `Acked:false`/`DispatchConsumed:false` en el estado devuelto, señal de lectura en un momento intermedio. No hay evidencia de que el producto pierda el ack.
- **Evidencia:** salida del run local: `cmd_socratica_test.go:266: ack ausente mientras el agente corre … DispatchAck:true … Acked:false`, `FAIL mem/adapters/primary/cli/socratica 31.822s`. Reintento aislado: `go test -race ./adapters/primary/cli/socratica -run TestCmdSocratica -count=3` → `ok 30.365s`.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** sustituir la lectura única después de `waitFile("started")` por una espera con plazo sobre el estado persistido, como ya hace `waitFile` para el fichero:

  ```go
  dispatch := e.waitFile("started")
  var f domain.RefinementFlow
  for i := 0; i < 200; i++ {
      f = e.flow("codex")
      if f.DispatchAck && f.DispatchID == dispatch {
          break
      }
      time.Sleep(25 * time.Millisecond)
  }
  if !f.DispatchAck || f.DispatchID != dispatch {
      t.Fatalf("ack ausente mientras el agente corre: %+v", f)
  }
  ```

- **Validación del cierre:** ejecutar la suite completa con `-race` y `-count=3` en varias cargas; el subtest debe pasar sin depender del orden de escrituras entre el agente falso y la base.

## 3. Recomendaciones de resiliencia

1. **Eliminar el N+1 de `BuildReviewStatus` antes de volver a fusionar en `main`:** el release v2.67.0 ya está publicado, pero el check de `main` queda rojo; una consulta agrupada por ronda resuelve el test sin relajar el contrato SC-008.
2. **Hacer que los umbrales de rendimiento sean estables por plataforma:** cuando un test mide 2 s en Windows y 0,4 s en Linux, fijar el presupuesto por runner o medir operaciones lógicas evita falsos rojos que nadie distingue de una regresión real.
3. **Esperas con plazo en tests con agentes falsos (H-02):** `waitFile` ya existe; usar el mismo patrón para el estado en base elimina la dependencia del orden de escrituras entre procesos.
4. **Registrar el cierre de H-01 en la documentación:** los informes de auditoría siguen contando el HIGH como `ESCALATED` porque son fotografías del momento; HCD-090 lo cerró y HCD-091 cerró tres sospechosos. Una nota de cierre evita que el lector se quede con el veredicto antiguo.
5. **Mantener la política de no reescribir el tag publicado:** cualquier corrección posterior va en un commit nuevo de `main`; no conviene mover `v2.67.0` ni republiar assets, porque ya tienen checksums y descargas registradas.

## 4. Veredictos y límites

**ACR, veredicto APPROVED.** Objetivo `9fa6e9a` / `22780862…`, dos revisores sobre el mismo target congelado, independencia `degraded: same-model`, una ronda inicial, cero hallazgos, cero contradicciones y cero correcciones. `C-001` (HIGH) fue re-adjudicado como **RESOLVED** por ambos revisores con canarios ejecutados en tres shells; los tres sospechosos heredados quedan asentados y la evidencia de los revisores indica que los dos de HCD-091 están corregidos en el código actual. El veredicto no autoriza commit, push, merge, despliegue ni publicación.

**ADM, riesgo BAJO** para el estado auditado: un hallazgo medio confirmado en CI y uno bajo sospechoso, sin fugas de PII o credenciales ni pérdida de datos, y con el defecto de seguridad HIGH cerrado. `v2.67.0` está publicada con sus seis assets, pero el check de `main` posterior al merge quedó en rojo por H-01 y HCD-091 aún no está fusionada.

Esta revisión no garantiza ausencia de otros defectos, no cubre exhaustivamente todas las escrituras ni las 2 082 rutas del proyecto, no valida instalaciones remotas ni la plataforma Windows real de forma interactiva, y no autoriza commit, push, merge, despliegue ni publicación.
