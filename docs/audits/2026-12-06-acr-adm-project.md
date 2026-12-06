# Informe ACR + ADM del proyecto

Fecha: 2026-12-06. Revisión auditada: `5791278325d1cd6d9027cdfcab2fe962c5c9d045`, tree `6b0dfc2877406739e51e2fe7ea70f85a258d9d05`, 2035 archivos en el alcance y 113 en el delta. Al congelar, el árbol estaba limpio salvo `hcd/HCD-082-el-historial-hcd-se-mantiene-solo-al-con.md`, unidad activa no versionada que queda fuera del target. Alcance: proyecto completo, priorizado por riesgo, como seguimiento del informe [2026-12-03](2026-12-03-acr-adm-project.md) (`63b051f`). ACR: revisión `acr_ad17d566-459d-4703-8ab5-da16ee50cbab`, enlazada a `acr_36688092-2f2e-48f9-b7f7-62aa5e0c1e44`. La auditoría no modificó código de producción ni hizo commits.

## 1. Resumen de salud del código

**Lenguajes / tecnologías detectadas:** producción en Go 1.27 (`go.mod` 1.27.0) con SQLite/FTS, MCP y TUI; instalador en TypeScript/Node y scripts en shell; CI en YAML. Go de prueba, `testdata/`, `specs/`, `docs/` y `evidence/` no se atribuyen a producción.

**Nivel de riesgo general: BAJO**, con cobertura incompleta declarada al final. No hay fugas de PII, credenciales o recursos reproducidas en esta revisión. Los cierres de las auditorías anteriores siguen vigentes: redacción única en `domain.ProtectText`, validación de metadatos antes de escribir, `renameNoReplace` sin sobrescritura, escrituras atómicas, clientes HTTP con timeout y CI con acciones fijadas por SHA y `govulncheck` en release. Los dos hallazgos nuevos son de baja severidad y afectan a la salida de `mem gc --empty-stores`, no a la integridad de los datos: en el peor caso el store queda intacto y se informa.

**Evaluación breve:** el proyecto mantiene defensas de capa única bien situadas y las suites Go, del plugin OpenCode y del instalador pasan, incluida la detección de carreras en dominio, casos de uso y persistencia. El hallazgo confirmado es una línea de éxito que se imprime aunque no se haya retirado nada; el otro es una pérdida de diagnóstico donde un fallo de `os.Rename` se clasifica como «en uso», comportamiento que además está fijado por una prueba. Ninguno filtra datos ni corrompe estado.

**Resultado:** 2 hallazgos (**0 críticos, 0 altos, 0 medios, 2 bajos**), con 1 confirmado por inspección determinista y 1 sospechoso por decisión de diseño probada. ACR: **0 CONFIRMED, 2 SUSPECT, 0 contradicciones, 0 INFO**. Sin correcciones ni rondas de rejuicio. Límites: inspección priorizada por riesgo sobre 2035 archivos, no línea por línea; no se ejecutaron escáneres de CVE/secretos ni Windows real en este entorno; no se validaron agentes remotos ni cobertura combinada local.

### Método ACR y alcance

Revisión de seguimiento `acr_ad17d566-459d-4703-8ab5-da16ee50cbab`, congelada sobre el mismo digest para los dos revisores. Octopus autorizó la delegación de ambas unidades (`review`, `read_only`, contextos aislados). Los dos revisores recibieron el mismo contrato, el delta `63b051f..HEAD` (113 archivos) y el hallazgo heredado; no se compartió el resultado de uno con el otro. Independencia efectiva **degraded / same-model**: ambos revisores usaron el mismo modelo con contextos separados, y el ledger lo registra así. Una ronda inicial, cero rondas de corrección.

- **Revisor A:** conjunto vacío. Inspeccionó además `.github/workflows/test.yml` y `release.yml` y confirmó que no hay `pull_request_target`, permisos amplios en PR ni `continue-on-error` sobre comprobaciones de seguridad.
- **Revisor B (B-001 / C-001, B-002 / C-002):** dos hallazgos LOW sobre `gc --empty-stores`, ambos SUSPECT al no ser corroborados por el revisor A.
- **Heredado 445:** ningún revisor lo reportó de nuevo. El canario `TestHCDLens_RepoMissingPathsNoOcultaRutasReales` pasa y confirma el cierre de HCD-075; el caso del nombre base compartido sigue siendo el comportamiento decidido en HCD-074.

**Resultado formal del ledger: APPROVED.** No implica autorización para commitear, publicar ni liberar.

### Linaje y estado de cierre de los hallazgos heredados

| Hallazgo anterior | Cierre verificado en `5791278` | Evidencia actual |
|---|---|---|
| 445 (baja): `RepoMissingPaths` filtraba rutas ausentes reales | `domain/hcd_lens.go:84-91` sustituye el prefijo por `mcpMethodPaths`, lista exacta de métodos con dos o más barras; el comentario ya no afirma que el filtro no oculta nada. | Canario `TestHCDLens_RepoMissingPathsNoOcultaRutasReales` pasa; también `...MetodosYNombres` y `...RepoMissingPaths`. |
| H-01 (alta): recorte antes de redactar | `adapters/secondary/hcdfiles/workspace.go:244` aplica `domain.ProtectText` a la salida completa antes de `tail`; `application/usecases/hcd.go` mantiene la segunda protección. | Verificado en fuente en la auditoría anterior; las suites `hcdfiles` pasan de nuevo. |
| H-02 (media): timeout con pipes heredados | `workspace.go:236-237` configura el árbol de procesos y `WaitDelay=1s`; `process_unix.go` usa `Setpgid` y `SIGKILL` al grupo; `process_windows.go` usa `taskkill /T /F`. | Fuente leída; build `GOOS=windows` cubierto en CI; Windows real no ejecutado localmente. |
| H-03 (alta): `filepath`/`topic_key` sin proteger | `domain/memory.go:64-68` rechaza metadatos protegidos en toda escritura; `insertMemory` valida antes del upsert; las lecturas aplican `ProtectText`. | Suites de persistencia y `go test -race` pasan. |
| 11-27 C-001 (media): `verify --stale` revalidaba solo el subgrupo con comando | `application/usecases/hcd.go:410-414` falla cerrado con `ErrValidation` si quedan tareas caducadas con evidencia manual. | Fuente leída; rama `len(manual) > 0` precede al bucle de reejecución. |
| 11-27 C-002 (baja): contrato de `CodeGraphProvider` desactualizado | `application/ports/code_graph_provider.go:12-25` describe `init`/`index`/`sync` en proceso detached y `GOMEMORY_NO_CODE_REFRESH`; el proveedor coincide. | Fuente leída; contrato y ejecución alineados. |

### Cobertura y validación

| Comprobación | Resultado |
|---|---|
| `go build ./...`, `go vet ./...`, `go mod verify`, `git diff --check` | Pasa |
| `go test ./...` | Pasa; 38 paquetes. Contrato 78.9 s, integración 38.8 s, casos de uso 34.2 s, persistencia 27.9 s |
| `go test -race ./domain/... ./application/... ./adapters/secondary/persistence/...` | Pasa; casos de uso 96.2 s |
| `node --test infrastructure/plugin/opencode/gomemory.test.mjs` | Pasa 68/68 |
| `npm --prefix installer run typecheck` y `npm --prefix installer test` | Pasa; instalador 24/24 |
| `bash -n` sobre scripts de `scripts/` y plantillas | Pasa |
| CI: acciones fijadas por SHA, `permissions: contents: read` en PR, `govulncheck` en release | Revisado; sin `pull_request_target`, sin `continue-on-error` sobre seguridad |
| Canario del heredado 445 (`go test ./domain -run TestHCDLens_RepoMissingPaths`) | Pasa, tres pruebas |
| Escaneo dirigido de credenciales en `docs/evidence/` | Sin coincidencias de `Bearer`, `api_key`, `sk-` ni `ghp_` |
| Grafo de código (`codegraph_explore`) | Usado para rutas de llamada y blast radius; fuente verificada en disco |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | No disponibles en el host; no instalados. `govulncheck` sí corre en el job de release de CI |
| CVE actuales, escaneo exhaustivo de secretos, Windows real, agentes remotos, cobertura combinada | No ejecutados |

## 2. Hallazgos y fugas detectadas

| ID / origen / ledger | Severidad | Estado ADM / ACR | Problema |
|---|---|---|---|
| H-01 / B-001 / C-001 | Baja | CONFIRMADO / SUSPECT | `gc --empty-stores` imprime éxito aunque retire 0 stores |
| H-02 / B-002 / C-002 | Baja | SOSPECHOSO / SUSPECT | Un fallo de `rename` se informa como «en uso: se conserva» |

### H-01: línea de éxito incondicional en `gc --empty-stores`

- **Categoría:** Éxito falso / salida engañosa.
- **Severidad:** Baja. El store queda intacto y las líneas previas de «en uso» o «a medias» informan del motivo; el defecto es la última línea `✓`, que contradice esos avisos.
- **Estado:** CONFIRMADO en ADM por inspección determinista; SUSPECT en ACR (un solo revisor).
- **Ubicación:** `adapters/primary/cli/cmd_gc.go:89-106`, impresión final en `:106`.
- **Ruta de alcance:** `CmdGC` (`cmd_gc.go:134-140`) → `hasFlag(args, "--empty-stores")` → `gcEmptyStores` (`:36`) → `persistence.RetireEmptyStores` (`:89`) → impresión final (`:106`).
- **Análisis de vulnerabilidad:** `gcEmptyStores` recorre `res.InUse` y `res.Failed` y después emite, sin condición, `humanf("✓ %d store(s) retirado(s), %s liberados.\n", len(res.Retired), ...)`. Entre `FindEmptyStores` (`:58`) y `RetireEmptyStores` (`:89`) puede abrir la base otro proceso; `retirarStore` devuelve entonces `(false, "", nil)` (`empty_stores.go:243-246`), que `RetireEmptyStores` clasifica como `InUse` sin error (`:227-237`). Con `len(res.Retired)==0` y `liberado==0`, la última línea dice «✓ 0 store(s) retirado(s), 0 B liberados» y el proceso termina con código 0. El usuario ve primero los avisos, pero el cierre de la salida afirma éxito.
- **Evidencia:** determinista en fuente. `cmd_gc.go:106` no está dentro de ningún `if`; `empty_stores.go:240-255` documenta y aplica el retorno `(false,"",nil)`; `empty_stores_test.go:305-367` (`TestEmptyStores_EnUso`) reproduce el estado `InUse` con un proceso auxiliar que mantiene la base abierta.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** condicionar la línea de éxito y dejar un mensaje neutro cuando no se retiró nada.

  ```go
  var liberado int64
  for _, s := range res.Retired {
      liberado += s.Bytes
  }
  if len(res.Retired) == 0 {
      humanln("No se retiró ningún store; revisa los avisos anteriores.")
      return
  }
  humanf("✓ %d store(s) retirado(s), %s liberados.\n", len(res.Retired), humanize.Bytes(uint64(liberado)))
  ```

- **Validación del cierre:** canario en `adapters/primary/cli/cmd_gc_empty_stores_test.go` que fuerce `len(res.Retired)==0` (bloqueo concurrente o `renameStore` inyectado que falla) y compruebe que la salida no contiene `✓ 0 store(s)`; con el código actual el canario falla. La prueba existente de retirada correcta debe seguir mostrando el `✓`.

### H-02: un fallo real de `rename` se informa como «en uso»

- **Categoría:** Error tragado / diagnóstico insuficiente.
- **Severidad:** Baja. Es decisión de diseño explícita y probada, no una regresión: el store permanece intacto, pero se pierde la causa cuando el fallo no es concurrencia.
- **Estado:** SOSPECHOSO en ADM / SUSPECT en ACR. `TestEmptyStores_Retirada` (`empty_stores_test.go:244-262`) inyecta un error de `renameStore` y espera exactamente `res.InUse`, así que el comportamiento está codificado; el hallazgo se refiere solo al coste diagnóstico de colapsar dos causas en un mismo estado.
- **Ubicación:** `adapters/secondary/persistence/empty_stores.go:254-256` (`retirarStore`); consumidor `adapters/primary/cli/cmd_gc.go:93-95`.
- **Ruta de alcance:** `CmdGC` → `gcEmptyStores` → `RetireEmptyStores` → `retirarStore` → `renameStore` → `res.InUse` → mensaje «en uso: se conserva».
- **Análisis de vulnerabilidad:** `if err := renameStore(s.Dir, destino); err != nil { return false, "", nil }` descarta el error. `RetireEmptyStores` solo distingue `err != nil` (va a `Failed`), `retirado` y el resto (va a `InUse`). Un error de permisos, de directorio no vacío o de sistema de archivos se presenta al usuario como si otro proceso tuviera la base abierta, y no hay forma de corregirlo desde el mensaje. El efecto es seguro —no se borra nada—, pero el diagnóstico induce a error.
- **Evidencia:** `empty_stores.go:254-256` descarta `err`; `:227-235` clasifica; `cmd_gc.go:93-95` imprime la causa atribuida; `empty_stores_test.go:244-262` confirma que la clasificación es intencionada. `renameStore` es variable inyectable (`empty_stores.go:45`), por lo que el escenario es reproducible sin tocar el repositorio.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** separar «bloqueado» de «no se pudo renombrar» conservando el error, sin cambiar el efecto de no borrar.

  ```go
  // En retirarStore: el bloqueo ajeno sigue siendo (false, "", nil),
  // pero un fallo de rename conserva la causa.
  if err := renameStore(s.Dir, destino); err != nil {
      return false, "", fmt.Errorf("renombrar store %s: %w", s.Key, err)
  }
  ```

  Con este cambio el store pasa a `res.Failed` y `cmd_gc.go:96-98` muestra el error real. Requiere actualizar `TestEmptyStores_Retirada`, que hoy espera `InUse`; por eso no se aplicó en una auditoría de solo lectura.
- **Validación del cierre:** canario que inyecte un fallo de `renameStore` y exija que el mensaje distinga «no se pudo renombrar: …» de «en uso: se conserva», junto con `TestEmptyStores_EnUso` sin cambios para garantizar que la concurrencia sigue clasificándose como `InUse`.

## 3. Recomendaciones de resiliencia

1. Una línea de éxito (`✓`) solo debe imprimirse cuando la operación ocurrió. Con cero elementos, usar un mensaje neutro; los avisos previos no compensan un `✓` posterior.
2. No colapsar causas distintas en un mismo estado: si un error real y una condición esperada tienen el mismo efecto, conservar el error para diagnóstico aunque el resultado externo sea idéntico.
3. Fijar los canarios en la capa que consume los datos. El `✓` se imprime en `cmd_gc.go`, no en `RetireEmptyStores`; una prueba solo de la función pura no detectaría H-01.
4. Cuando estén disponibles, incorporar `gitleaks`/`semgrep`/`shellcheck` a `test.yml` junto al `govulncheck` ya presente en release: las suites verdes no cubren fugas ni heurísticas de salida.
5. Repetir la verificación de H-02 en Windows real y la de H-01 con un segundo proceso que abra la base entre el listado y la retirada; el código compila en Windows y la carrera es determinista en el modelo, pero ninguna de las dos ejecuciones se hizo en este entorno.

## 4. Veredictos y límites

**ACR, veredicto APPROVED.** Objetivo `5791278` / `6b0dfc2`, dos revisores sobre el mismo target, independencia `degraded: same-model`, una ronda inicial, 0 confirmados, 2 SUSPECT (LOW), 0 contradicciones, 0 correcciones. Sin rejuicio porque no hubo hallazgos confirmados ni autorización para corregir.

**ADM, riesgo BAJO**, con un hallazgo bajo confirmado por inspección determinista y uno sospechoso por decisión de diseño probada; cero fugas de datos, credenciales o recursos reproducidas. Las reproducciones, cuando hicieron falta, se basaron en código y datos sintéticos; el árbol sigue limpio salvo por este informe y la unidad HCD-082 no versionada.

Esta revisión no garantiza ausencia de otros defectos, no cubre exhaustivamente las 2035 rutas ni todas las escrituras, no valida instalaciones remotas ni la plataforma Windows real, y no autoriza commit, push, merge, despliegue ni publicación.
