# Informe ACR + ADM del proyecto

Fecha: 2026-12-07. Revisión auditada: `6bca36e4c845fe4406628e7f1a28aa0a7762d370` (v2.66.5), tree `ad9a109d3939945e551c02711de500164eedd9c9`, 2064 archivos en el alcance y 94 en el delta. Árbol limpio al congelar. Alcance: proyecto completo, priorizado por riesgo, como seguimiento del informe [2026-12-06](2026-12-06-acr-adm-project.md) (`5791278`). El delta son 12 commits: HCD-082 a HCD-088 más las preparaciones de release v2.66.0 a v2.66.5. ACR: revisión `acr_460a1b3f-0e7a-4341-89c4-bec5f5c5291e`, enlazada a `acr_ad17d566-459d-4703-8ab5-da16ee50cbab`. La auditoría no modificó código de producción ni hizo commits.

## 1. Resumen de salud del código

**Lenguajes / tecnologías detectadas:** producción en Go 1.27 con SQLite/FTS5, MCP y TUI; plugin y settings en TypeScript/Node; scripts en shell; CI en YAML. Go de prueba, `testdata/`, `specs/`, `docs/` y `evidence/` no se atribuyen a producción.

**Nivel de riesgo general: MEDIO**, con cobertura incompleta declarada al final. Sube respecto al informe anterior por un hallazgo confirmado de severidad media: `mem doctor --strict` termina con éxito cuando la comprobación del índice de búsqueda falla, y `mem doctor --fix` no propone reparación en ese caso. Un segundo hallazgo, confirmado por inspección en ADM pero no corroborado en ACR, indica que la reparación FTS5 no fusiona segmentos y deja el texto antiguo físicamente en la base aunque el doctor informe «al día». No hay fugas de PII, credenciales o recursos reproducidas, ni pérdida de datos.

**Evaluación breve:** los dos hallazgos del informe anterior están cerrados y verificados por canarios ejecutables (HCD-083 y HCD-085). Las nuevas superficies —refresco del historial al leer (HCD-082), procedencia Git de instintos (HCD-084), comprobación de escritura de originales (HCD-086), reconciliación del índice FTS5 (HCD-087) y puerta de versión de agy (HCD-088)— pasan sus suites y las comprobaciones mecánicas. El punto débil está en la capa de diagnóstico: un error de comprobación se trata como ausencia de problema, y la acción de reparación se presenta como equivalente a `mem optimize` sin serlo.

**Resultado:** 3 hallazgos (**0 críticos, 0 altos, 2 medios, 1 bajo**). ACR: **1 CONFIRMED (MEDIUM), 2 SUSPECT (1 MEDIUM y 1 LOW), 0 contradicciones, 0 INFO**. Sin correcciones ni rondas de rejuicio: el único hallazgo confirmado es MEDIUM y la política de corrección automática cubre solo CRITICAL/HIGH, además de que la petición fue de solo análisis.

### Método ACR y alcance

Revisión de seguimiento `acr_460a1b3f-0e7a-4341-89c4-bec5f5c5291e`, congelada sobre el mismo digest para los dos revisores. Octopus autorizó la delegación de ambas unidades (`review`, `read_only`, contextos aislados). Los dos revisores recibieron el mismo contrato, el delta `5791278..HEAD` (94 archivos) y los dos hallazgos heredados; no se compartió el resultado de uno con el otro. Independencia efectiva **degraded / same-model**: ambos revisores usaron el mismo modelo con contextos separados, y el ledger lo registra así. Una ronda inicial, cero rondas de corrección.

- **Revisor A:** A-001 (MEDIUM, fail-open en `doctor`) y A-002 (LOW, contexto no propagado en el refresco del historial).
- **Revisor B:** B-001 (MEDIUM, fusión FTS5 ausente en la reparación) y B-002 (LOW, fail-open en `doctor`).
- **Equivalencia:** A-001 y B-002 describen el mismo defecto causal —error de `ReconcileSearchIndex` no contado como problema— y se clasifican juntos como **C-002 CONFIRMED**, con la severidad mayor de las dos (MEDIUM).
- **Hallazgos heredados 446 y 447:** ningún revisor los reportó de nuevo. Sus canarios pasan y los cierres siguen vigentes; ambos archivos habían cambiado precisamente para cerrarlos.

**Resultado formal del ledger: APPROVED.** No implica autorización para commitear, publicar ni liberar.

### Linaje y estado de cierre de los hallazgos heredados

| Hallazgo anterior | Cierre verificado en `6bca36e` | Evidencia actual |
|---|---|---|
| 446 (baja): `gc --empty-stores` anunciaba éxito con 0 retirados | `adapters/primary/cli/cmd_gc.go:108-112` condiciona el `✓` a `len(res.Retired) > 0` y emite «No se retiró ningún store; revisa los avisos anteriores». | `TestCmdGCEmptyStores_SinRetirosNoAnunciaExito` pasa (HCD-083). |
| 447 (baja): causa del `rename` fallido se ocultaba como «en uso» | `empty_stores.go:64-68` añade `RenameErrors`; `:232-245` conserva la causa; `cmd_gc.go:93-101` la muestra. | `TestCmdGCEmptyStores_MuestraCausaDelRenombrado` pasa (HCD-085). |
| 445 (baja): `RepoMissingPaths` filtraba rutas ausentes reales | `domain/hcd_lens.go` no cambió en este delta. | El canario `TestHCDLens_RepoMissingPathsNoOcultaRutasReales` se ejecutó en la auditoría anterior; no se re-adjudica aquí. |
| H-01/H-02/H-03 (2026-11): redacción, timeout de pipes y metadatos protegidos | Sin cambios que los afecten en el delta; `ProtectText` y `ValidateMemoryMetadata` siguen en los puntos de escritura y lectura. | Suites de `hcdfiles`, persistencia y `go test -race` pasan de nuevo. |

### Cobertura y validación

| Comprobación | Resultado |
|---|---|
| `go build ./...`, `go vet ./...`, `go mod verify`, `git diff --check` | Pasa |
| `go test ./...` | Pasa; 38 paquetes. Contrato 87.5 s, integración 45.4 s, casos de uso 42.4 s, persistencia 31.5 s, CLI 28.4 s |
| `go test -race ./domain/... ./application/... ./adapters/secondary/persistence/...` | Pasa; casos de uso 109.3 s, persistencia 146.4 s |
| `node --test infrastructure/plugin/opencode/gomemory.test.mjs` | Pasa 68/68 |
| `npm --prefix installer run typecheck` y `npm --prefix installer test` | Pasa; instalador 24/24 |
| `bash -n` sobre scripts de `scripts/` y plantillas | Pasa |
| Canarios de los cierres 446/447 | Pasan, tres pruebas en `cmd_gc_empty_stores_nothing_test.go` |
| Canarios de HCD-082 y HCD-087 | Pasan: `TestIndexHistory_RefreshNoRetiraPasos`, `TestReconcileSearchIndex`, `TestMemorySearchIndex_StaysInSyncWithMemories` |
| CI: acciones fijadas por SHA, `permissions: contents: read` en PR, `govulncheck` en release | `.github/workflows` no cambió en el delta; sigue vigente la validación del informe anterior |
| Escaneo dirigido de credenciales en `docs/evidence/` | Sin coincidencias de `Bearer`, `api_key`, `sk-` ni `ghp_` |
| Grafo de código (`codegraph_explore`) | Usado para rutas de llamada y blast radius; fuente verificada en disco |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | No disponibles en el host; no instalados. `govulncheck` corre en el job de release de CI |
| CVE actuales, escaneo exhaustivo de secretos, Windows real, agentes remotos, cobertura combinada | No ejecutados |

## 2. Hallazgos y fugas detectadas

| ID / origen / ledger | Severidad | Estado ADM / ACR | Problema |
|---|---|---|---|
| H-01 / C-002 / A-001+B-002 | Media | CONFIRMADO / CONFIRMED | `doctor --strict` y `--fix` tratan un fallo de comprobación del índice como «sin problema» |
| H-02 / C-001 / B-001 | Media | CONFIRMADO / SUSPECT | La reparación FTS5 no fusiona segmentos y deja el texto antiguo en la base |
| H-03 / C-003 / A-002 | Baja | SOSPECHOSO / SUSPECT | El refresco del historial ignora el contexto del llamador |

### H-01: `mem doctor --strict` y `--fix` fallan abierto ante un error del índice

- **Categoría:** Fail-open / diagnóstico / puerta para scripts y CI.
- **Severidad:** Media. No hay pérdida de datos ni fuga, pero una puerta `--strict` usada en automatización pasa con el índice sin verificar, y `--fix` no ofrece remedio.
- **Estado:** CONFIRMADO en ACR (dos revisores de forma independiente) y en ADM por inspección determinista.
- **Ubicación:** `adapters/primary/cli/cmd_doctor_search_index.go:24-39` (`withSearchIndex`) y `:43-46` (`searchIndexFixStep`); consumidor `adapters/primary/cli/cmd_doctor.go:173-175`.
- **Ruta de alcance:** `mem doctor [--strict] [--fix]` → `collectDoctor` → `withSearchIndex` → `ReconcileSearchIndex(ctx, project, true)` → `err != nil` → `search_index.error` → `problems` sin incrementar → `--strict` sale 0 y `buildFixPlan` no incluye el índice.
- **Análisis de vulnerabilidad:** `ReconcileSearchIndex` devuelve `(0, err)` en las ramas de fallo (`search_index_reconcile.go:54,72,79,85,88`). `withSearchIndex` guarda el error en `s.Error` pero solo incrementa `st.problems` si `n > 0`, condición que nunca se cumple cuando hay error. `searchIndexFixStep` exige `Divergent > 0`, así que tampoco entra en el plan de `--fix`. Resultado: una base con `sqlite_master` ilegible, SQLite ocupado o definición FTS no reconocida se reporta como sana, con `search_index.error` en el JSON pero `problems: 0` y código de salida 0. El contraste dentro del propio doctor está en `cmd_doctor_fix.go:53-56`, que sí cuenta `InstinctGlobalErr` como degradación visible.
- **Evidencia:** determinista en fuente; las pruebas `cmd_doctor_search_index_test.go:50-95` cubren divergencia > 0 y reparación, pero ninguna cubre `err != nil`. HCD-087 (`hcd/HCD-087-…md:17,32`) define la divergencia como problema y exige que `--strict` falle; el fallo de la comprobación quedó fuera del conteo.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** contar el error como problema; conservar el mensaje para el JSON y la salida humana.

  ```go
  n, err := deps.MaintenanceRepo.ReconcileSearchIndex(ctx, deps.Project, true)
  s := &doctorSearchIndexJSON{Divergent: n}
  if err != nil {
      s.Error = domain.StripTerminalControls(err.Error())
      st.problems++ // un índice no verificable no es "al día"
  }
  st.searchIndex = s
  if n > 0 {
      st.problems++
  }
  return st
  ```

  `searchIndexFixStep` puede seguir sin proponer escritura cuando no se sabe cuántas filas reparar, pero `printDoctorSearchIndex` ya distingue `s.Error != ""` y el `--strict` debe fallar.
- **Validación del cierre:** canario que sustituya `MaintenanceRepo` por uno que devuelve `(0, errors.New("SYNTH-DB-LOCK"))` y compruebe tres cosas: `problems >= 1` en `mem doctor --json`, `search_index.error` presente y `CmdDoctor --strict` terminando con código 1. Con el código actual `problems == 0` y la salida es 0.

### H-02: la reparación FTS5 no fusiona segmentos

- **Categoría:** Fuga de datos (residuo físico) / integridad de la reparación.
- **Severidad:** Media. El texto antiguo no aparece en `mem search` porque FTS5 lo marca como borrado, pero permanece en los segmentos del mismo archivo de base hasta una fusión; la acción de `--fix` se llama «como mem optimize» e informa «al día».
- **Estado:** CONFIRMADO en ADM por inspección determinista; SUSPECT en ACR (un solo revisor).
- **Ubicación:** `adapters/secondary/persistence/search_index_reconcile.go:93-101`; consumidor `adapters/primary/cli/cmd_doctor_search_index.go:20,54-57,71`; contraste en `optimize_storage.go:252-260` y `maintenance.go:335-357`.
- **Ruta de alcance:** `mem doctor --fix` → `searchIndexFixStep` (`cmd_doctor_search_index.go:43-58`) → `MaintenanceRepository.ReconcileSearchIndex(..., false)` → `repositories.go:404-406` → bucle `DELETE` + `INSERT` en `memory_search`.
- **Análisis de vulnerabilidad:** en FTS5, un `DELETE` solo marca el término como borrado; el texto sigue en los segmentos antiguos hasta una fusión. El propio proyecto lo documenta en `maintenance.go:335-338` y por eso `limpiarIndiceDeMemorias` fuerza la fusión en `:355`, y `OptimizeStorage` lo hace en `optimize_storage.go:258`. La reparación de HCD-087 no incluye ese paso: tras borrar y reinsertar la fila divergente, el texto previo sigue físicamente presente. La prueba `search_index_reconcile_test.go:96-98` solo verifica que la búsqueda no lo encuentra (tombstone lógico), no la desaparición del segmento. El efecto es acotado —no es consultable por la tool de búsqueda— pero contradice la etiqueta de la remedy y el mensaje «al día».
- **Evidencia:** fuente de los cuatro archivos citados; `optimize_storage.go:258` ejecuta `INSERT INTO memory_search (memory_search) VALUES ('optimize')` después de reconciliar, y `search_index_reconcile.go` no contiene esa sentencia.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** extraer la fusión a un helper compartido y llamarlo desde la reparación cuando haya filas cambiadas. La forma más pequeña es hacerlo dentro del propio `reconcileSearchIndex`, así `mem optimize` y `doctor --fix` comparten garantía:

  ```go
  for _, m := range pendientes {
      if _, err := q.ExecContext(ctx, `DELETE FROM memory_search WHERE rowid = ? OR memory_id = ?`, m.id, m.id); err != nil {
          return 0, fmt.Errorf("reparar índice de búsqueda: %w", err)
      }
      if _, err := q.ExecContext(ctx, `INSERT INTO memory_search (rowid, title, content, memory_id) VALUES (?, ?, ?, ?)`,
          m.id, m.title, m.content, m.id); err != nil {
          return 0, fmt.Errorf("reparar índice de búsqueda: %w", err)
      }
  }
  if len(pendientes) > 0 {
      if _, err := q.ExecContext(ctx, `INSERT INTO memory_search (memory_search) VALUES ('optimize')`); err != nil {
          return 0, fmt.Errorf("fusionar índice de búsqueda: %w", err)
      }
  }
  ```

  La firma y los llamadores no cambian; conviene revisar `limpiarIndiceDeMemorias` para usar el mismo helper y no duplicar la heurística de fusión.
- **Validación del cierre:** canario en `search_index_reconcile_test.go` que inserte una memoria con un término sintético (`SYNTH-OLD-TERM`), fuerce una fila desfasada, ejecute la reconciliación y consulte la tabla FTS directamente por ese término —no mediante `Search`— esperando cero filas. Con el código actual el término sigue presente; con la fusión desaparece. Las pruebas existentes de `mem optimize` deben seguir pasando.

### H-03: el refresco del historial ignora la cancelación del llamador

- **Categoría:** Concurrencia / cancelación.
- **Severidad:** Baja. Requiere que haya fichas divergentes y una cancelación simultánea del cliente; el efecto es trabajo en segundo plano y retención temporal de un bloqueo de escritura SQLite, no corrupción.
- **Estado:** SOSPECHOSO en ADM / SUSPECT en ACR; confianza media en el revisor.
- **Ubicación:** `application/usecases/history_query.go:29-34` y `:47-49`; `adapters/primary/cli/cmd_mcp_history_tools.go:21-31`; `adapters/primary/cli/cmd_plan_context.go:65-70`; `index_history.go:89-93`; `memory.go:146-159`.
- **Ruta de alcance:** tools MCP `hcd_history` y `get_plan_context` → handler con `ctx` → `HistoryQuery.List` / `buildPlanContextDocFull` → `Refresh(context.Background())` → `IndexHistory.run` → `UpsertDigest` → `beginMemoryTx`.
- **Análisis de vulnerabilidad:** ni `List` ni `Refresh` aceptan un `context.Context`, así que los handlers MCP no pueden propagar la cancelación del cliente. Una vez terminada la petición, el backfill puede seguir haciendo upserts; `beginMemoryTx` reintenta hasta 50 veces con espera creciente (≈6,6 s) sin consultar `ctx`, manteniendo presión sobre el bloqueo de escritura. La decisión HCD-082 de refresco en lectura es correcta; falta el cableado del contexto.
- **Evidencia:** `history_query.go:48` usa `context.Background()` explícitamente; el handler de `cmd_mcp_history_tools.go` recibe `ctx` y lo descarta; `memory.go:146-159` no comprueba cancelación en el bucle de reintentos.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** añadir `ctx` a `List` y a `Refresh`, propagarlo desde los handlers y comprobarlo en el bucle de reintentos:

  ```go
  func (q *HistoryQuery) List(ctx context.Context, text, file string) ([]HistoryItem, error) {
      q.Refresh(ctx)
      // ...
  }

  for attempt := 0; attempt < 50; attempt++ {
      if err := ctx.Err(); err != nil {
          return nil, err
      }
      tx, err := db.Begin()
      // ...
  }
  ```

- **Validación del cierre:** canario que cancele el contexto antes de invocar `List` con fichas divergentes y compruebe que no se emite ningún `UpsertDigest` después de la cancelación; y prueba de que un `ctx` cancelado hace fallar `beginMemoryTx` en el primer intento en vez de reintentar.

## 3. Recomendaciones de resiliencia

1. **Fail-closed en el diagnóstico:** si una comprobación no se pudo realizar, debe contar como problema. Un campo `error` junto a `problems: 0` y salida 0 es exactamente el patrón que `doctor --strict` existe para evitar.
2. **Una reparación que se nombra «como mem optimize» debe serlo:** si la acción promete paridad con otra herramienta, compartir el código o al menos la garantía, y verificar el residuo físico, no solo el resultado de la búsqueda.
3. **Un único helper de fusión FTS5:** `limpiarIndiceDeMemorias`, `OptimizeStorage` y ahora `reconcileSearchIndex` repiten la sentencia `optimize`; centralizarla evita que una nueva vía de escritura olvide el paso.
4. **Propagar `ctx` de extremo a extremo en las tools MCP:** las firmas sin contexto impiden cancelar trabajo en segundo plano; fijar la cancelación con un canario, no solo con inspección.
5. Incorporar `gitleaks`/`semgrep`/`shellcheck` a `test.yml` junto al `govulncheck` de release, y repetir la verificación en Windows real y con agentes remotos; las suites verdes no cubren estas rutas.

## 4. Veredictos y límites

**ACR, veredicto APPROVED.** Objetivo `6bca36e` / `ad9a109d`, dos revisores sobre el mismo target, independencia `degraded: same-model`, una ronda inicial, 1 CONFIRMED (MEDIUM), 2 SUSPECT (1 MEDIUM y 1 LOW), 0 contradicciones, 0 correcciones. El veredicto no está bloqueado porque no hay confirmados CRITICAL o HIGH; el hallazgo confirmado es MEDIUM y queda fuera de la política de corrección automática. Sin rejuicio.

**ADM, riesgo MEDIO**, con dos hallazgos medios (uno confirmado por ambos revisores, otro confirmado por inspección) y uno bajo sospechoso; cero fugas de PII o credenciales reproducidas y cero pérdidas de datos. El único cambio en el repositorio durante la auditoría es este informe.

Esta revisión no garantiza ausencia de otros defectos, no cubre exhaustivamente las 2064 rutas ni todas las escrituras, no valida instalaciones remotas ni la plataforma Windows real, y no autoriza commit, push, merge, despliegue ni publicación.
