# Informe ACR + ADM — gomemory v2.73.0

**Fecha:** 2026-12-14
**Revisión auditada:** `45378b2e59f5516bfa22ec8e9a3476cdef01c472` (merge de `release/v2.73.0`, HCD-107 y HCD-108), tree `9ceef7c3802714ad1e085d8851b7c5ecfba0da6f`, **árbol limpio**.
**Target congelado:** digest de alcance `bb56003e79646d1598056132c0899170bed604ff` (git hash-object de `git ls-files -s` sobre el alcance).
**Alcance elegido:** superficies de producción — `adapters/`, `application/`, `domain/`, `infrastructure/`, `assets/`, `version/`, `installer/`, `scripts/`, `.github/workflows/` y manifiestos; 490 archivos Go de producción. Tests, specs, hcd/ y documentación se usaron solo como evidencia. Tipo de revisión: **solo lectura**, sin correcciones ni commit.
**Ledger ACR:** `acr_8dcf5ad9-ebab-4637-aebd-1a167801aa36`.

---

## Parte A — Revisión Adversarial por Consenso (ACR)

| Campo | Valor |
|---|---|
| Target | Repositorio @ `45378b2`, digest `bb56003e…604ff` |
| Independencia | **DEGRADED** — dos sesiones aisladas con lenses distintas, mismo modelo (`hy4-flash-free`). No se reclama diversidad de modelos. |
| Rondas | 1 revisión inicial, 0 rondas de corrección (sin autorización de escritura) |
| Revisores | A (corrección/estado/concurrencia/errores) y B (seguridad/fugas/recursos/i18n/CI), contra el mismo target congelado, sin acceso cruzado |
| CONFIRMED | 0 |
| SUSPECT | 2 (C-001 ← A-001, C-002 ← B-001), ambos MEDIUM |
| CONTRADICTION | 0 |
| INFO | 0 |
| Correcciones / re-juicio | Ninguna (fuera de autorización) |

Los dos revisores encontraron defectos distintos, sin corroboración independiente del mismo mecanismo; por el protocolo ACR permanecen **SUSPECT**. No hay contradicciones materiales ni hallazgos CRITICAL/HIGH confirmados.

**VEREDICTO ACR: APPROVED.** Significa únicamente que el target satisfizo este protocolo de revisión; no autoriza commit, merge, publicación ni despliegue, y no convierte los SUSPECT en defectos confirmados por consenso.

> Umbrales: la Parte B (ADM) marca los mismos dos puntos como `CONFIRMADO` porque el auditor verificó directamente el código y su ruta de alcance. No hay conflicto: ACR exige dos revisores independientes para `CONFIRMED`; ADM admite demostración determinista por el auditor.

---

## Parte B — Auditoría Defensiva Multilenguaje (ADM)

### 1. Resumen de salud del código

- **Lenguajes / tecnologías detectadas:** Go 1.27.5 (producción y tests), TypeScript (instaladores `bootstrap.ts`/`core.ts`), JSON y plantillas `.tmpl` (i18n ES/EN), YAML (CI, `.goreleaser.yml`), Markdown y shell (`scripts/`).
- **Nivel de riesgo general:** **MEDIO**. No hay fugas de credenciales/PII, inyecciones por concatenación, ni errores tragados nuevos en las superficies inspeccionadas. Los dos hallazgos son de integridad de contrato y agotamiento de recursos, con impacto acotado pero demostrable.
- **Evaluación:** el proyecto conserva convenciones sólidas y verificables: escritura atómica con `os.Rename` y permisos restrictivos en `hcdfiles`, protección de `-wal`/`-shm` en persistencia, `ProtectText` antes de recortar (HCD-043), terminación de árbol de procesos y `WaitDelay` (HCD-045), redacción por catálogo i18n y deduplicación en la cola de avisos. Los cuatro SUSPECT de la auditoría de 2026-12-11 (v2.71.0) están **corregidos y verificados en HEAD** por la serie HCD-101 (`1f0eb8c`, tests `hcd101_test.go` y `hcd101_agy_doctor_test.go`): regex `/plan` anclado, `push` deduplicado, instrucciones MCP por catálogo con `lang`, y `doctor` con `agyExpandWired`. Las tres fugas de 2026-11-06 (HCD-043/044/045) siguen cerradas. Los dos puntos débiles están en el adaptador de impacto de codegraph, que rompe su contrato de solo lectura, y en el buffer de salida de `Workspace.Run`.
- **Resultado:** 2 hallazgos (0 críticos, 0 altos, 2 medios, 0 bajos), ambos CONFIRMADO por verificación determinista. Inspección dirigida a las superficies indicadas; no garantiza ausencia de defectos en el resto del repositorio ni en ejecución real con codegraph instalado.

**Cobertura y validación**

| Comprobación | Resultado |
|---|---|
| `git rev-parse HEAD` / `git status --porcelain` | Pasa — `45378b2…`, árbol limpio, sin deriva del target |
| `git diff --check` sobre el rango v2.72/v2.73 | Pasa — sin errores de whitespace |
| `go build ./...` (Go 1.27.5) | Pasa |
| `go vet ./...` | Pasa — sin salida |
| `go test ./...` | Pasa — todos los paquetes en verde (`tests/contract` 151s, `usecases` 106s, `persistence` 47s) |
| Trazas con `codegraph_explore` para ambos hallazgos | Pasa — ruta de alcance y código verificado |
| Revisión de cierres previos (v2.71.0 HCD-101 y 2026-11-06) | Pasa — no reaparecen; no se re-reportan |
| Búsqueda de secretos en superficies de producción | Pasa — sin credenciales reales; patrones `AKIA…`/`ghp_…` del repo son fixtures sintéticos preexistentes |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | **No disponibles** en el host; no se instalaron (`govulncheck` corre en CI de release) |
| Reproducción con codegraph externo instalado | **No disponible**; evidencia estática, de contrato y de traza |

### 2. Hallazgos y fugas detectadas

| ID | Severidad | Estado | Problema |
|---|---|---|---|
| H-01 | Media | CONFIRMADO (ACR: C-001 SUSPECT, fuente A) | `mem hcd analyze/impact` ejecuta `codegraph sync` y puede lanzar `mem code-refresh` aunque su contrato es de solo lectura |
| H-02 | Media | CONFIRMADO (ACR: C-002 SUSPECT, fuente B) | `Workspace.Run` acumula sin límite toda la salida del comando de evidencia durante hasta 10 min |

#### H-01 — Mutación del índice desde una consulta declarada de solo lectura

- **Categoría:** Integridad / violación de contrato / efecto secundario inesperado
- **Severidad:** Media · **Estado:** CONFIRMADO (ACR: SUSPECT, fuente A)
- **Ubicación:** `adapters/secondary/codegraph/codegraphcli/relations.go:79-82` (con `application/usecases/hcd.go:314-324`, `application/usecases/hcd_impact.go:80-102`, `adapters/secondary/codegraph/codegraphcli/impact.go:68,:168`)
- **Ruta de alcance:** `mem hcd analyze --json` → `adapters/primary/cli/hcd/execute.go:252` → `HCD.Analyze` → `computeImpact` → `CompositeImpactAnalyzer.AffectedTests/Cycles` → `Provider` → `ensureRelationsReady` → `runAllowed(ctx, "sync", "-q", root)` → `MaybeRefresh()` si falla → ejecutable desacoplado `mem code-refresh` (`init`/`index`/`sync`).
- **Análisis de vulnerabilidad:** `application/ports/code_impact.go:8-10` exige «operaciones estrictamente de solo lectura (HCD-108)» y `Analyze` se documenta como consulta de coherencia. Sin embargo, cuando `codegraph status --json` informa cambios pendientes, el adaptador escribe el índice (`sync`) dentro de la consulta. Peor aún: `runAllowed` fija `queryTimeout=3s` y `cmd.WaitDelay=200ms`; si el sync sobrepasa el plazo durante una escritura, el proceso se termina a mitad de la escritura, dejando el índice en estado inconsistente. La lista blanca `allowedQuerySubcommands` (`relations.go:27-37`) afirma no incluir subcomandos mutadores y sin embargo incluye `sync`. El efecto es invisible para quien solo pidió analizar: se muta un recurso compartido y se dispara un proceso en segundo plano.
- **Evidencia:** verificado por el auditor con `codegraph_explore`: `relations.go:79-82` (`current.pending()>0` → `sync` → `MaybeRefresh`), `relations.go:49-54` (plazo de 3 s sobre el sync), `impact.go:68,:168` (llamadas desde `AffectedTests` y `Cycles`), `hcd_impact_fallback.go:177,:209` (dispatch del `Provider` como analizador principal) e `infrastructure/container.go:583` (`firstCodeImpact` lo cablea). Contrato verificado en `application/ports/code_impact.go`.
- **Código corregido propuesto (no aplicado):** fallar cerrado en modo consulta: nunca sincronizar ni lanzar refresco desde la ruta de lectura.
  ```go
  // ensureRelationsReady solo observa; sincronizar es una operación explícita
  // del maintenance path, no una consulta (HCD-108).
  func (p *Provider) ensureRelationsReady(ctx context.Context) (stale bool, warning string, err error) {
      data, err := p.runAllowed(ctx, "status", "--json", p.root)
      // ... validación igual ...
      if current.pending() > 0 {
          return true, "Aviso: codegraph tiene cambios pendientes; ejecuta el sync explícitamente antes de medir impacto.", nil
      }
      return false, "", nil
  }
  ```
  y retirar `"sync": true` de `allowedQuerySubcommands` para que ninguna consulta pueda invocarlo.
- **Validación del cierre:** test con un binario `codegraph` espía que registra su argv: simular `status --json` con `pending_changes>0` y ejecutar `mem hcd analyze --json`. Debe devolver `stale=true` con aviso y **no** registrar ninguna llamada `sync` ni `code-refresh`. El test falla con la implementación actual. Comprobar además que el archivo de índice no cambia de mtime.

#### H-02 — Buffer sin límite en la salida del comando de evidencia

- **Categoría:** Fuga de recursos / agotamiento de memoria
- **Severidad:** Media · **Estado:** CONFIRMADO (ACR: SUSPECT, fuente B)
- **Ubicación:** `adapters/secondary/hcdfiles/workspace.go:23,:238-244,:355-365`; consumo en `application/usecases/hcd.go:473`
- **Ruta de alcance:** `mem hcd verify --task N -- <command>` → `adapters/primary/cli/hcd/execute.go` → `HCD.Verify` → `Workspace.Run` → `sh -c <command>` con `cmd.Stdout`/`cmd.Stderr` apuntando al mismo `bytes.Buffer`.
- **Análisis de vulnerabilidad:** `os/exec` copia la salida del hijo directamente al buffer mientras corre; no hay `io.LimitReader` ni escritor acotado. `tail()` se aplica **después** de `cmd.Run()`, así que solo recorta el extracto final de 2000 bytes / 20 líneas, nunca la acumulación. Con `defaultTimeout=10min`, un comando verbose (`go test -v` prolongado, `yes`, un bucle que escriba en stdout) crece la memoria del proceso `mem` sin límite hasta ser OOM-killed, con pérdida de la evidencia y del estado de la sesión. El proyecto ya resuelve este problema en el camino hermano: `adapters/secondary/generator/exec.go:34-53` usa `boundedBuffer` con cancelación al exceder el tope, y `install_native.go:98-103` acota logs a 64 KiB.
- **Evidencia:** verificado por el auditor con `codegraph_explore` y lectura nativa: `workspace.go:238-239` asigna el buffer sin límite, `:240` ejecuta antes que `:244` `tail(domain.ProtectText(out.String()))`, `:23` fija 10 min y `:24-25` el extracto a 2000 bytes/20 líneas. Ruta de alcance confirmada en `usecases/hcd.go:473`. La mención del revisor B a una tool MCP `hcd_verify` fue **descartada**: el catálogo (`domain/mcp_tools.go`) solo expone `hcd_history` y `hcd_rename`; la ruta real es la CLI.
- **Código corregido propuesto (no aplicado):** reutilizar el patrón acotado con fail-closed.
  ```go
  const maxRunOutput = 8 << 20

  type cappedBuffer struct {
      buf      bytes.Buffer
      overflow bool
  }

  func (c *cappedBuffer) Write(p []byte) (int, error) {
      if c.overflow { return len(p), nil } // drenar sin retener
      left := maxRunOutput - c.buf.Len()
      if len(p) > left {
          c.buf.Write(p[:left])
          c.overflow = true
          return len(p), errOutputCapped
      }
      return c.buf.Write(p)
  }
  // en Run:
  var out cappedBuffer
  cmd.Stdout, cmd.Stderr = &out, &out
  err := cmd.Run()
  if out.overflow { return -1, "", fmt.Errorf("salida de evidencia excede %d bytes", maxRunOutput) }
  ```
  mantener `ProtectText` antes de `tail` (HCD-043).
- **Validación del cierre:** test con un comando que emite más de 8 MiB y plazo corto: debe devolver error de salida excedida, con consumo de memoria acotado, y no persistir una evidencia falsamente verde. El test falla con la implementación actual. `TestRunTerminaLosDescendientesAlVencerElPlazo` debe seguir pasando.

### 3. Recomendaciones de resiliencia

1. **Separar observación de mantenimiento:** ninguna tool ni comando presentado como consulta (`analyze`, `impact`, `search_code`, `get_symbol`) debe escribir el índice. La decisión de sincronizar debe ser explícita y estar fuera del plazo de 3 s de una consulta; si hay cambios pendientes, devolver `stale=true` y un remedio.
2. **Acotar toda salida de proceso:** generalizar `boundedBuffer` a todos los puntos donde `os/exec` escribe en memoria (`hcdfiles.Workspace.Run`, cualquier futuro `cmd.Output()` sobre comandos verbosos), con fail-closed y drenaje del pipe para no bloquear al hijo.
3. **Fijar regresiones en CI:** los dos cierres propuestos son tests deterministas y baratos; añadirlos a `adapters/secondary/codegraph/codegraphcli/relations_test.go`, `tests/contract/hcd108_impact_test.go` y `adapters/secondary/hcdfiles/workspace_test.go`.
4. **Alinear la lista blanca con su nombre:** `allowedQuerySubcommands` debe contener exclusivamente subcomandos sin efectos; `sync` pertenece a la lista de mantenimiento. Un test de contrato puede afirmar que la intersección es vacía.
5. **Herramientas pendientes:** ejecutar `govulncheck`, `staticcheck` y `gitleaks` sobre esta misma revisión cuando estén disponibles, para completar cadena de suministro y secretos.

---

## Límites y estado final

- Auditoría **dirigida a las superficies de producción en el target congelado**; no cubre el contenido completo de `specs/`, `hcd/` ni `docs/`, ni una sesión real con codegraph externo instalado.
- **No se aplicaron correcciones**: el usuario pidió revisión e informe. Las propuestas de código son borradores mínimos para su revisión; ninguno se ejecutó.
- El veredicto `APPROVED` del ACR no autoriza publicación ni despliegue. Los dos SUSPECT requieren corroboración de un segundo revisor independiente (o ejecución de los tests propuestos) para convertirse en CONFIRMED por consenso; la ADM ya los considera CONFIRMADO por demostración directa.
