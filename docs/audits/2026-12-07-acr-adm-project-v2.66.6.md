# Informe ACR + ADM del proyecto — v2.66.6

Fecha: 2026-12-07. Revisión auditada: `01712d996e15ba497b71c4a878893a0f0dfa5c51` (v2.66.6), tree `46e02876abe53748b359ea02b5706b0c166e3eea`. Al congelar, el árbol tenía un único archivo no versionado: el informe anterior `docs/audits/2026-12-07-acr-adm-project.md`; todo hallazgo se refiere al commit auditado. Alcance: seguimiento del informe sobre `6bca36e` (v2.66.5), con_delta de 10 archivos y 2 commits (`0dbeb0e` corrección del doctor, `01712d9` preparación de release). ACR: revisión `acr_fd23fd7a-afd3-4f88-a40e-d6f3f141c962`, enlazada a `acr_460a1b3f-0e7a-4341-89c4-bec5f5c5291e`. La auditoría no modificó código de producción ni hizo commits.

## 1. Resumen de salud del código

**Lenguajes / tecnologías detectadas:** producción en Go 1.27 con SQLite/FTS5, MCP y TUI; plugin de OpenCode e instalador en TypeScript/Node; scripts en shell; CI en YAML. Go de prueba, `testdata/`, `specs/`, `docs/` y `evidence/` no se atribuyen a producción.

**Nivel de riesgo general: BAJO**, con dos sospechas heredadas aún abiertas (una MEDIA, una BAJA) y cobertura incompleta declarada al final. Baja respecto al informe anterior: su único hallazgo CONFIRMED (MEDIUM), el fail-open de `mem doctor` ante errores del índice de búsqueda, fue corregido por el mantenedor en `0dbeb0e` y verificado de forma independiente por los dos revisores de esta ronda.

**Evaluación breve:** el delta es pequeño y está bien acotado: dos commits, uno de corrección y uno de release. La corrección convierte un error de comprobación en problema visible, mantiene la causa en el JSON y en la salida humana, no propone una reparación que no se puede hacer y añade canarios de subprocess para `--strict` y `--fix`. Las suites completas, el detector de carreras, el plugin y el instalador pasan. Quedan dos deudas ya conocidas fuera del delta —el residuo físico de FTS5 tras `doctor --fix` y la no propagación de `ctx` en el refresco del historial— que siguen siendo sospechas, no regresiones.

**Resultado:** 0 hallazgos nuevos (**0 críticos, 0 altos, 0 medios, 0 bajos**); 1 hallazgo confirmado anterior **cerrado y verificado**; 2 sospechosos heredados **abiertos**. ACR: **0 CONFIRMED, 0 SUSPECT, 0 contradicciones, 0 INFO**. Sin correcciones ni rondas de rejuicio en esta revisión: la petición fue de solo análisis y no había hallazgos que corregir.

### Método ACR y alcance

Revisión de seguimiento `acr_fd23fd7a-afd3-4f88-a40e-d6f3f141c962`, congelada sobre el mismo tree digest para ambos revisores. Octopus autorizó delegar las dos unidades (`review`, `read_only`, contextos aislados, presupuesto 14 000 tokens de contexto y 1 000 de salida por revisor). Los dos revisores recibieron el mismo contrato, el delta `6bca36e..01712d9` y los dos hallazgos heredados; no se compartió el resultado de uno con el otro. Independencia efectiva **degraded / same-model**: ambos usaron el mismo modelo con contextos separados; el ledger lo registra así. Una ronda inicial, cero rondas de corrección.

- **Revisor A:** sin hallazgos; re-adjudicación de C-002 como **RESOLVED** con evidencia en `cmd_doctor_search_index.go:30-46`, `cmd_doctor.go:97,112,119,173-175`, `cmd_doctor_fix.go:229-240` y los canarios nuevos.
- **Revisor B:** sin hallazgos; re-adjudicación de C-002 como **RESOLVED** con evidencia en `cmd_doctor_search_index.go:36-38,44`, `cmd_doctor.go:173-175`, `cmd_doctor_fix.go:231-240` y verificación de que no hay doble conteo ni regresión en el plan de reparación.
- **Hallazgos heredados 448 y 450:** ningún revisor los reportó de nuevo. Sus archivos (`search_index_reconcile.go`, `history_query.go`) no cambiaron en el delta, por lo que siguen asentados como SUSPECT y no se re-adjudican aquí.

**Resultado formal del ledger: APPROVED.** No implica autorización para commitear, publicar ni liberar.

### Linaje y estado de cierre

| Hallazgo | Estado en `01712d9` | Evidencia |
|---|---|---|
| C-002 / H-01 (MEDIUM, CONFIRMED en el informe anterior): `doctor --strict`/`--fix` fallaban abierto ante error del índice | **CERRADO Y VERIFICADO** por ambos revisores | `0dbeb0e` cambia la condición a `if err != nil || n > 0 { st.problems++ }`; canarios `TestDoctorStrict_IndiceNoVerificable` y `TestDoctorFix_IndiceNoVerificable` |
| 448 / H-02 (MEDIUM, SUSPECT): la reparación FTS5 no fusiona segmentos | **ABIERTO**, sin cambios en el delta | `search_index_reconcile.go:93-102` sigue sin `INSERT INTO memory_search (memory_search) VALUES ('optimize')`; `optimize_storage.go` y `maintenance.go:335-359` sí lo hacen |
| 450 / H-03 (LOW, SUSPECT): refresco del historial ignora `ctx` | **ABIERTO**, sin cambios en el delta | `history_query.go:47-48` mantiene `List(text, file)` y `Refresh(context.Background())`; `memory.go:146-159` reintenta sin consultar `ctx` |
| 446, 447 (bajas, cerradas en HCD-083/HCD-085) | Cerradas y vigentes | Canarios `TestCmdGCEmptyStores_SinRetirosNoAnunciaExito` y `TestCmdGCEmptyStores_MuestraCausaDelRenombrado` pasan en `go test ./...` |

### Cobertura y validación

| Comprobación | Resultado |
|---|---|
| `go build ./...`, `go vet ./...`, `go mod verify`, `git diff --check` | Pasa |
| `go test ./...` | Pasa; 38 paquetes. CLI 25,2 s, contrato 96,4 s, integración 39,9 s, setup 5,1 s |
| `go test -race ./domain/... ./application/... ./adapters/secondary/persistence/...` | Pasa (caché de la ejecución previa sobre el mismo código) |
| `node --test infrastructure/plugin/opencode/gomemory.test.mjs` | Pasa 68/68 |
| `npm --prefix installer run typecheck` y `npm --prefix installer test` | Pasa; instalador 24/24 |
| `bash -n` sobre `scripts/*.sh` | Pasa |
| Canarios nuevos del cierre de C-002 | Pasan dentro del paquete CLI; cubren exit 1 en `--strict`, `problems=1`, `search_index.error`, 0 acciones de escritura en `--fix` y conservación de la reparación de divergencia real |
| Escaneo dirigido de credenciales en `docs/evidence/` | Sin coincidencias de `Bearer`, `api_key`, `sk-` ni `ghp_` |
| Grafo de código (`codegraph_explore`) | Usado para rutas de llamada y blast radius de FTS5, historial y persistencia |
| CI: acciones fijadas por SHA, `permissions: contents: read` en PR, `govulncheck` en release | `.github/workflows` no cambió en el delta; sigue vigente la validación del informe anterior |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | No disponibles en el host; no instalados. `govulncheck` corre en el job de release de CI |
| CVE actuales, escaneo exhaustivo de secretos, Windows real, agentes remotos, cobertura combinada | No ejecutados |

## 2. Hallazgos y fugas detectadas

| ID / origen / ledger | Severidad | Estado ADM / ACR | Problema |
|---|---|---|---|
| H-01 / C-002 anterior | Media | **CERRADO Y VERIFICADO** / RESOLVED por A y B | `doctor --strict` y `--fix` trataban un fallo de comprobación del índice como «sin problema» |
| H-02 / 448 | Media | SOSPECHOSO HEREDADO / asentado | La reparación FTS5 no fusiona segmentos y deja el texto antiguo en la base |
| H-03 / 450 | Baja | SOSPECHOSO HEREDADO / asentado | El refresco del historial ignora la cancelación del llamador |

### H-01: `mem doctor --strict` y `--fix` fallaban abierto ante un error del índice — CERRADO

- **Categoría:** Fail-open / diagnóstico / puerta para scripts y CI.
- **Severidad:** Media (no había pérdida de datos ni fuga, pero una puerta `--strict` podía pasar con el índice sin verificar).
- **Estado:** CERRADO Y VERIFICADO. Conectado en ACR por los dos revisores de forma independiente.
- **Ubicación:** `adapters/primary/cli/cmd_doctor_search_index.go:30-46`; consumidores `adapters/primary/cli/cmd_doctor.go:97,112,119,173-175` y `cmd_doctor_fix.go:229-240`.
- **Ruta de alcance:** `mem doctor [--strict] [--fix]` → `collectDoctor` → `withSearchIndex` → `ReconcileSearchIndex(ctx, project, true)` → `(0, err)` → `search_index.error` → `problems`.
- **Análisis de vulnerabilidad (estado anterior):** `ReconcileSearchIndex` devuelve `(0, err)` en todas sus ramas de fallo; `withSearchIndex` guardaba el error pero solo incrementaba `problems` si `n > 0`, condición imposible con error. `--strict` terminaba con 0 y `buildFixPlan` no incluía el índice.
- **Evidencia del cierre:** `0dbeb0e` aplica `if err != nil || n > 0 { st.problems++ }` (incremento único, sin doble conteo); `searchIndexFixStep` exige además `Error == ""`, así que un índice no verificable no ofrece reindexar. `cmd_doctor_fix.go:231-240` emite «no se pudo comprobar el índice de búsqueda; revisa el error…» cuando no hay pasos. Los canarios `TestDoctorStrict_IndiceNoVerificable` y `TestDoctorFix_IndiceNoVerificable` usan un repo que devuelve `(0, errors.New("SYNTH-DB-LOCK"))` y verifican exit 1, `problems=1`, `search_index.error`, `divergent=0` y `writeAttempts=0`. La corrección de divergencia real sigue ofrecida (`cmd_doctor_search_index_test.go:149-169`).
- **Validación del cierre:** ejecutada: `go test ./...` pasa con los dos canarios nuevos; los dos revisores confirmaron de forma independiente que no hay regresión en JSON, conteo ni plan de reparación.

### H-02: la reparación FTS5 no fusiona segmentos — SOSPECHOSO HEREDADO, SIGUE ABIERTO

- **Categoría:** Fuga de datos (residuo físico) / integridad de la reparación.
- **Severidad:** Media. El texto antiguo no aparece en `mem search` porque FTS5 lo marca como borrado, pero permanece en los segmentos del archivo de base hasta una fusión; la acción `doctor --fix` se etiqueta como equivalente a `mem optimize` e informa «al día».
- **Estado:** SOSPECHOSO heredado (consensus_id 448), asentado; no re-adjudicado porque su archivo no cambió en el delta. Confiable por inspección determinista en ADM, sin reproducción de lectura física del segmento.
- **Ubicación:** `adapters/secondary/persistence/search_index_reconcile.go:93-102`; contraste en `optimize_storage.go` y `maintenance.go:335-359`.
- **Ruta de alcance:** `mem doctor --fix` → `searchIndexFixStep` → `MaintenanceRepository.ReconcileSearchIndex(..., false)` → bucle `DELETE` + `INSERT` en `memory_search`.
- **Análisis de vulnerabilidad:** el propio proyecto documenta en `maintenance.go:335-338` que un `DELETE` en FTS5 solo marca el término como borrado y que el texto sigue en segmentos antiguos hasta una fusión; por eso `limpiarIndiceDeMemorias` y `OptimizeStorage` fuerzan la fusión. `reconcileSearchIndex` no incluye ese paso. Efecto acotado: no consultable por la tool de búsqueda, pero contradice la etiqueta del remedio.
- **Evidencia:** `reconcileSearchIndex` no contiene la sentencia `INSERT INTO memory_search (memory_search) VALUES ('optimize')`; `optimize_storage.go:258` y `maintenance.go:355` sí la contienen. La prueba `search_index_reconcile_test.go` solo verifica que la búsqueda no encuentra el texto (tombstone lógico).
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** ejecutar la fusión al final de la reconciliación real cuando haya filas cambiadas, dentro del misma transacción:

  ```go
  if len(pendientes) > 0 {
      if _, err := q.ExecContext(ctx, `INSERT INTO memory_search (memory_search) VALUES ('optimize')`); err != nil {
          return 0, fmt.Errorf("fusionar índice de búsqueda: %w", err)
      }
  }
  ```

- **Validación del cierre:** canario que inserte un término sintético (`SYNTH-OLD-TERM`), fuerce una fila desfasada, ejecute la reconciliación y consulte la tabla FTS directamente por ese término —no mediante `Search`— esperando cero filas. Con el código actual el término sigue presente.

### H-03: el refresco del historial ignora la cancelación del llamador — SOSPECHOSO HEREDADO, SIGUE ABIERTO

- **Categoría:** Concurrencia / cancelación.
- **Severidad:** Baja. Requiere fichas divergentes y cancelación simultánea del cliente; el efecto es trabajo en segundo plano y retención temporal de un bloqueo de escritura SQLite, no corrupción.
- **Estado:** SOSPECHOSO heredado (consensus_id 450), asentado; no re-adjudicado porque su archivo no cambió en el delta. Confianza media.
- **Ubicación:** `application/usecases/history_query.go:29-34,47-49`; `adapters/secondary/persistence/memory.go:146-159`.
- **Ruta de alcance:** tools MCP `hcd_history` y `get_plan_context` → handler con `ctx` → `HistoryQuery.List` → `Refresh(context.Background())` → `IndexHistory.run` → `UpsertDigest` → `beginMemoryTx`.
- **Análisis de vulnerabilidad:** ni `List` ni `Refresh` reciben un `context.Context` utilizable desde el handler, así que la cancelación del cliente no detiene el backfill; `beginMemoryTx` reintenta hasta 50 veces con espera creciente (≈6,6 s) sin consultar `ctx`, manteniendo presión sobre el bloqueo de escritura.
- **Evidencia:** `history_query.go:48` usa `context.Background()` explícitamente; `memory.go:146-159` no comprueba cancelación en el bucle de reintentos.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** añadir `ctx` a `List` y propagarlo al `Refresh` y al bucle de reintentos, comprobando `ctx.Err()` antes de cada `Begin`.
- **Validación del cierre:** canario que cancele el contexto antes de invocar `List` con fichas divergentes y compruebe que no se emite ningún `UpsertDigest` después de la cancelación; y prueba de que un `ctx` cancelado hace fallar `beginMemoryTx` en el primer intento.

## 3. Recomendaciones de resiliencia

1. **Consolidar el fail-closed del doctor como contrato:** el patrón «campo `error` junto a `problems: 0` y salida 0» ya está corregido y cubicado por canarios; conviene citar `TestDoctorStrict_IndiceNoVerificable` en la documentación de `--strict` para que futuras comprobaciones nuevas hereden la regla.
2. **Una reparación que se nombra «como mem optimize» debe serlo (H-02):** compartir la garantía de fusión FTS5 entre `mem optimize`, `limpiarIndiceDeMemorias` y `reconcileSearchIndex`, y verificar el residuo físico, no solo el resultado de la búsqueda.
3. **Un único helper de fusión FTS5:** centralizar la sentencia `optimize` evita que una nueva vía de escritura olvide el paso.
4. **Propagar `ctx` de extremo a extremo en las tools MCP (H-03):** las firmas sin contexto impiden cancelar trabajo en segundo plano; fijar la cancelación con un canario, no solo con inspección.
5. **Ampliar las comprobaciones mecánicas en CI:** incorporar `gitleaks`/`semgrep`/`shellcheck` junto al `govulncheck` de release, y repetir la verificación en Windows real y con agentes remotos; las suites verdes no cubren estas rutas.

## 4. Veredictos y límites

**ACR, veredicto APPROVED.** Objetivo `01712d9` / `46e02876`, dos revisores sobre el mismo target congelado, independencia `degraded: same-model`, una ronda inicial, cero hallazgos, cero contradicciones y cero correcciones. El único confirmed de la revisión anterior fue re-adjudicado como RESOLVED por ambos revisores; la corrección la aplicó el mantenedor en `0dbeb0e`, antes de esta revisión, por lo que no se registró una ronda de corrección en el ledger. El veredicto no autoriza commit, push, merge, despliegue ni publicación.

**ADM, riesgo BAJO** para el delta auditado: cero hallazgos nuevos, un cierre verificado y dos sospechas heredadas abiertas de impacto limitado; cero fugas de PII o credenciales reproducidas y cero pérdidas de datos. El único cambio en el repositorio durante la auditoría es este informe.

Esta revisión no garantiza ausencia de otros defectos, no cubre exhaustivamente todas las escrituras ni las 2 064 rutas del proyecto, no valida instalaciones remotas ni la plataforma Windows real, y no autoriza commit, push, merge, despliegue ni publicación.
