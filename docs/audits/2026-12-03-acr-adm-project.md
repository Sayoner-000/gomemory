# Informe ACR + ADM del proyecto

Fecha: 2026-12-03. Revisión auditada: `63b051f936ff3ed8499be4c712f6e489ec98066e` (v2.62.1), árbol limpio al congelar, digest de árbol `8c7bb0fa50b63589e1620a85e92715e88dcd95d8`, 1984 archivos versionados. Alcance: proyecto completo, priorizado por riesgo, como seguimiento del informe [2026-11-06](2026-11-06-acr-adm-project.md). ACR: revisión `acr_36688092-2f2e-48f9-b7f7-62aa5e0c1e44`, enlazada a `acr_8e552a63-8a6e-4369-8531-37b41317cb21`. La auditoría no modificó código de producción. El único hallazgo, H-01, se corrigió después en HCD-075 (v2.62.2); el cierre está en la sección 5.

## 1. Resumen de salud del código

**Lenguajes / tecnologías detectadas:** producción en Go 1.27 (`go.mod` 1.27.0, toolchain 1.27.4) con SQLite/FTS, MCP y TUI; instalador en TypeScript/Node y scripts en shell; CI en YAML. Go de prueba, `testdata/`, `specs/`, `docs/` y `evidence/` no se atribuyen a producción.

**Nivel de riesgo general: BAJO**, con cobertura incompleta declarada al final. No hay fugas de PII, credenciales o recursos reproducidas en esta revisión. Los tres defectos del informe anterior (dos altos y uno medio) están cerrados y verificados en fuente actual por ambos revisores. Queda un hallazgo bajo: un falso negativo en la lente `PATH-MISSING` de `mem hcd analyze`, que no afecta a la integridad de los datos ni impide cerrar una unidad.

**Evaluación breve:** el proyecto mantiene puntos únicos de redacción (`domain.ProtectText`), validación de metadatos antes de escribir, escrituras atómicas, clientes HTTP con timeout y límites de lectura, y CI con acciones fijadas por SHA, permisos mínimos y `govulncheck` en la fase de release. Las suites Go, del plugin OpenCode y del instalador pasan, incluida la detección de carreras en dominio, casos de uso y persistencia. El único defecto nuevo es una heurística que silencia un aviso; no filtra datos ni corrompe estado.

**Resultado:** 1 hallazgo (**0 críticos, 0 altos, 0 medios, 1 bajo**), reproducido de forma aislada. ACR: **0 CONFIRMED, 1 SUSPECT, 0 contradicciones, 0 INFO**. Sin correcciones ni rondas de rejuicio. Límites: inspección priorizada por riesgo sobre 1984 archivos, no línea por línea; no se ejecutaron escáneres de CVE/secretos ni Windows real en este entorno; no se validaron agentes remotos ni cobertura combinada local.

### Método ACR y alcance

Revisión de seguimiento `acr_36688092-2f2e-48f9-b7f7-62aa5e0c1e44`, congelada sobre el mismo digest para los dos revisores. Octopus autorizó la delegación de ambas unidades (`review`, `read_only`, contextos aislados). Los dos revisores recibieron el mismo contrato, el delta `1f3daaed..HEAD` (404 archivos) y la lista de tres hallazgos heredados; no se compartió el resultado de uno con el otro. Independencia efectiva **degraded / same-model**: ambos revisores usaron el mismo modelo con contextos separados, y el ledger lo registra así. Una ronda inicial, cero rondas de corrección.

- **A-001 / C-001:** falso negativo en `RepoMissingPaths` (SUSPECT, LOW). El orquestador reprodujo el comportamiento con un módulo temporal fuera del repositorio; en ADM se clasifica como CONFIRMADO por reproducción, sin alterar su clase SUSPECT en el ledger ACR.
- **Revisor B:** conjunto vacío; verificó además el cierre de los tres heredados.
- **Heredados 405, 406 y 407:** ningún revisor los reportó de nuevo; la verificación en fuente actual confirma los cierres de HCD-043, HCD-045 y HCD-044.

**Resultado formal del ledger: APPROVED.** No implica autorización para commitear, publicar ni liberar.

### Linaje y estado de cierre de los hallazgos heredados

Nota de proceso: al congelar se enlazó el ledger a la revisión terminal de 2026-11-06 (`acr_8e552a63…`), que era la referencia disponible en el informe consultado. Existía una revisión intermedia de 2026-11-27 (`acr_93a32f92-751b-40bc-b106-69db03cd8d2e`, @ `c8295be`) con dos SUSPECT propios y tres heredados; esos cinco hallazgos **no fueron re-adjudicados por el ledger de esta ronda**, pero se verificaron en fuente actual dentro de la ADM y figuran abajo. La próxima revisión de seguimiento debe enlazarse a `acr_93a32f92…` o a la terminal que le suceda.

| Hallazgo anterior | Cierre verificado en `63b051f` | Evidencia actual |
|---|---|---|
| H-01 (alta): recorte antes de redactar | `adapters/secondary/hcdfiles/workspace.go:244` aplica `domain.ProtectText` a la salida completa antes de `tail`; `application/usecases/hcd.go` mantiene la segunda protección. | Fuente leída; ambos revisores lo confirman; las pruebas `hcdfiles` pasan. |
| H-02 (media): timeout con pipes heredados | `workspace.go:236-237` configura el árbol de procesos y `WaitDelay=1s`; `process_unix.go:15-26` usa `Setpgid` y `SIGKILL` al grupo; `process_windows.go:21-42` usa `taskkill /T /F` y trata el código 128 como proceso ya terminado. | Fuente leída; build `GOOS=windows` comprobado en CI; Windows real no ejecutado localmente. |
| H-03 (alta): filepath/topic_key sin proteger | `domain/memory.go:64-68` rechaza metadatos protegidos en toda escritura; `insertMemory` valida antes del upsert; `privacy_maintenance.go` genera candidatos `memory_filepath` y `memory_topic_key`; las lecturas aplican `ProtectText`. | Fuente leída; suites de persistencia y `go test -race` pasan. |
| 11-27 C-001 (media): `verify --stale` revalidaba solo el subgrupo con comando | `application/usecases/hcd.go:410-414` falla cerrado con `ErrValidation` si quedan tareas caducadas con evidencia manual, antes de ejecutar ningún comando (HCD-070). | Fuente leída; la rama `len(manual) > 0` precede al bucle de reejecución. |
| 11-27 C-002 (baja): contrato de `CodeGraphProvider` desactualizado | `application/ports/code_graph_provider.go:12-25` describe ahora `init`/`index`/`sync` en proceso detached, plazo de 10 min y `GOMEMORY_NO_CODE_REFRESH`; `provider.go:28,153-194` coincide con el contrato. | Fuente leída; contrato y ejecución alineados. |
| 11-27 heredados 438/440/441: credenciales en reconciliación, `Show` reactivaba una unidad cancelada y `MoveDoc` pisaba el destino | `UpsertDigest` pasa por `insertMemory` → `ValidateMemoryMetadata` y omite rutas que necesitan saneado (`decision_history.go:85-108`); `SaveMetadata` actualiza solo campos de renombre, nunca `state`/`active` (`hcd_metadata.go:12-49`); `MoveDoc` usa `renameNoReplace` y falla si el destino existe (`workspace.go:71-93`). | Fuente leída; tres cierres vigentes, no re-adjudicados por este ledger. |

### Cobertura y validación

| Comprobación | Resultado |
|---|---|
| `go build ./...`, `go vet ./...`, `git diff --check` | Pasa |
| `go mod verify` | Pasa: todos los módulos verificados |
| `go test ./...` | Pasa; contrato 88.6 s, integración 48.9 s, casos de uso 38.0 s, persistencia 31.2 s, `hcdfiles` 15.4 s |
| `go test -race ./domain/... ./application/... ./adapters/secondary/persistence/...` | Pasa; casos de uso 95.4 s, persistencia 124.4 s |
| `node --test infrastructure/plugin/opencode/gomemory.test.mjs` | Pasa 68/68 |
| `npm --prefix installer run typecheck` y `npm --prefix installer test` | Pasa; instalador 24/24 |
| `bash -n` sobre 8 scripts shell (`scripts/`, plantillas y `install.sh`) | Pasa |
| CI: actions fijadas por SHA, `permissions: contents: read` en PR, `govulncheck` en release | Revisado; sin `pull_request_target`, sin `continue-on-error` sobre seguridad |
| Reproducción aislada del hallazgo H-01 (módulo temporal, datos sintéticos) | Reproducido: dos casos filtrados, control sin filtro |
| Grafo de código (`codegraph_explore`) | Usado para rutas de llamada y blast radius; fuente verificada en disco |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | No disponibles en el host; no instalados. `govulncheck` sí corre en el job de release de CI |
| CVE actuales, escaneo exhaustivo de secretos, Windows real, agentes remotos, cobertura combinada | No ejecutados |

## 2. Hallazgos y fugas detectadas

| ID / origen / ledger | Severidad | Estado ADM / ACR | Problema |
|---|---|---|---|
| H-01 / A-001 / C-001 | Baja | CONFIRMADO / SUSPECT; cerrado en HCD-075 | `RepoMissingPaths` descarta rutas ausentes reales y silencia `PATH-MISSING` |

### H-01: el filtro de rutas ausentes de `analyze` produce falsos negativos

- **Categoría:** Error lógico / validación de entrada (falso negativo en una lente de análisis).
- **Severidad:** Baja. No bloquea el cierre: `analyzeLenses` está documentado como avisos que nunca bloquean, y `PATH-MISSING` es `SeverityMedium`.
- **Estado:** CONFIRMADO en ADM (reproducido); SUSPECT en ACR (un solo revisor).
- **Ubicación:** `domain/hcd_lens.go:95-113` (`RepoMissingPaths`); consumidor `domain/hcd_stage.go:534-549` (`analyzeLenses`).
- **Ruta de alcance:** `mem hcd analyze` → `HCDState.Analyze` (`:471`) → `analyzeLenses` (`:534`) → `RepoMissingPaths` (`:95`) → emisión del único aviso `PATH-MISSING` (`:546-547`).
- **Análisis de vulnerabilidad:** la función recibe las rutas citadas que no existen y aplica tres heurísticas de exclusión. La primera excluye directorios de configuración de agente (correcto, son del HOME). La segunda excluye **toda** ruta sin extensión cuyo primer segmento pertenece a `mcpMethodNamespaces` (`tools`, `server`, `resources`, …), no solo los métodos MCP conocidos; un archivo real sin extensión bajo esos directorios queda fuera. La tercera excluye un nombre sin directorio cuando cualquier ruta citada con `/` comparte su `path.Base`; así, `foo.go` desaparece si el documento también cita `src/foo.go`, aunque el primero no exista y sea el que falta. El comentario de `:93-94` afirma que el filtro «no oculta nada real», pero ambas exclusiones son heurísticas y puede darse el caso contrario. Consecuencia: `analyze` informa una unidad sin avisos cuando existe una referencia rota.
- **Evidencia:** reproduce aislado con `go run .` en un módulo temporal (`replace mem => /Users/josegomezj/home/rcw/gomemory`), sin tocar el repositorio:

  ```text
  basename compartido: missing=[foo.go] cited=[src/foo.go] => []
  namespace MCP con ruta real: missing=[tools/scripts/build] cited=[tools/scripts/build] => []
  control sin filtro: missing=[docs/missing.md] cited=[docs/existing.md] => ["docs/missing.md"]
  ```

  Los dos primeros casos deberían conservar la ruta; el control muestra que el filtro no es globalmente conservador. `pathLike` (`domain/hcd_lens.go:33-39`) acepta `tools/scripts/build` por tener dos barras, y `foo.go` por su extensión, así que ambos pueden llegar a `CitedPaths`.

- **Código corregido (seguro y defensivo; propuesto, no aplicado):** separar lo inequívoco de lo dudoso en lugar de descartar silenciosamente, y estrechar el caso MCP a una lista cerrada de métodos. `domain.SeverityInfo` ya existe (`domain/finding.go:12`).

  ```go
  // RepoMissingPaths devuelve, por separado, las rutas ausentes ciertas y las
  // que solo son dudosas por una heurística; nunca silencia una duda.
  func RepoMissingPaths(missing, cited []string) (certain, uncertain []string) {
      bases := map[string]bool{}
      for _, c := range cited {
          if strings.Contains(c, "/") {
              bases[path.Base(c)] = true
          }
      }
      for _, p := range missing {
          first, _, nested := strings.Cut(p, "/")
          switch {
          case agentHomeConfigDirs[first]: // del HOME, nunca del repositorio
          case mcpMethodNames[p]:          // método MCP exacto, no cualquier archivo bajo tools/
          default:
              if (nested && mcpMethodNamespaces[first] && path.Ext(p) == "") || (!nested && bases[p]) {
                  uncertain = append(uncertain, p)
              } else {
                  certain = append(certain, p)
              }
          }
      }
      return certain, uncertain
  }
  ```

  En `analyzeLenses`, emitir `PATH-MISSING` con `SeverityMedium` para `certain` y `PATH-MISSING-UNCERTAIN` con `SeverityInfo` para `uncertain`. `mcpMethodNames` debe enumerar los métodos reales (`tools/call`, `tools/list`, `resources/templates/list`, `prompts/get`, etc.). La firma tiene tres llamadores y pruebas en `domain/hcd_lens_test.go`; hay que actualizarlos. Alternativa más conservadora: mantener la firma y añadir `RepoUncertainPaths` para solo avisar, aceptando la duplicación de heurística.

- **Validación del cierre:** canarios en `domain/hcd_lens_test.go` con los tres casos de la reproducción; esperado `certain=[docs/missing.md]`, `uncertain=[foo.go, tools/scripts/build]`. Las pruebas HCD-074 (`TestHCDLens_RepoMissingPathsMetodosYNombres`) deben seguir pasando: los métodos MCP reales dejan de ensuciar `PATH-MISSING` y pasan a `INFO`. Además, ejecutar `analyze` sobre una unidad con `foo.go` y `src/foo.go` citados debe mostrar el aviso INFO; hoy no muestra nada. Con el código actual los canarios fallan.

## 3. Recomendaciones de resiliencia

1. Separar «heurística de ruido» de «heurística de duda»: si una exclusión puede ocultar una ruta real, convertirla en aviso INFO en vez de descartarla. Aplicar el mismo criterio a cualquier filtro futuro de `CitedPaths`.
2. Mantener listas cerradas para identificadores de protocolo (métodos MCP, namespaces) en lugar de prefijos amplios: un prefijo también acepta rutas reales que empiezan igual.
3. Fijar cada cierre con un canario ejecutable en el nivel donde se consumen los datos (aquí, `analyzeLenses`), no solo en la función pura.
4. Incorporar a CI, cuando estén disponibles, `govulncheck` ya presente en release, más `gitleaks`/`semgrep` y `shellcheck` en `test.yml`; las suites verdes no cubren fugas ni heurísticas de filtrado.
5. Repetir la verificación de H-02 en Windows real: el código compila y el job de CI lo cubre, pero la ejecución local solo demostró el grupo de procesos Unix.

## 4. Veredictos y límites

**ACR, veredicto APPROVED.** Objetivo `63b051f` / `8c7bb0f`, dos revisores sobre el mismo target, independencia `degraded: same-model`, una ronda inicial, 0 confirmados, 1 SUSPECT (LOW), 0 contradicciones, 0 correcciones. Sin rejuicio porque no hubo hallazgos confirmados ni autorización para corregir.

**ADM, riesgo BAJO**, con un hallazgo bajo confirmado, cerrado después en HCD-075; cero fugas de datos, credenciales o recursos reproducidas. La reproducción usó datos sintéticos y un directorio temporal fuera del repositorio; el árbol sigue limpio salvo por este informe.

Esta revisión no garantiza ausencia de otros defectos, no cubre exhaustivamente las 1984 rutas ni todas las escrituras, no valida instalaciones remotas ni la plataforma Windows real, y no autoriza commit, push, merge, despliegue ni publicación.

## 5. Cierre de H-01 (HCD-075, v2.62.2)

Una revisión puntual del hallazgo, sobre la misma revisión `63b051f`, separó sus dos partes:

- **Namespaces MCP: defecto confirmado.** El filtro por prefijo ocultaba archivos sin extensión y también directorios citados con barra final (`CitedPaths` la quita) bajo `tools/`, `server/`, `resources/` y el resto de namespaces. Con datos sintéticos, tools/scripts/build, server/handlers/ y resources/static/ ausentes devolvían `[]`.
- **Nombre base compartido: comportamiento previsto.** HCD-074 lo decidió así. Si la ruta completa (src/foo.go) también falta, el aviso sale de ella; si existe, el nombre corto casi siempre la nombra a ella. Solo queda el caso ambiguo de un foo.go en la raíz distinto del anidado, que se acepta.

La corrección aplicada es más pequeña que la propuesta de la sección 2 y no cambia la firma de `RepoMissingPaths` ni añade el aviso `PATH-MISSING-UNCERTAIN`. `mcpMethodNamespaces` se sustituye por `mcpMethodPaths`, una lista exacta de los métodos MCP que `pathLike` llega a tomar por rutas: los de dos barras o más (`resources/templates/list`, `notifications/{resources,tools,prompts,roots}/list_changed` y `notifications/resources/updated`). Los métodos de una barra, como `tools/list`, no pasan `pathLike` y no necesitan filtro. El comentario de `RepoMissingPaths` ya no afirma que el filtro no oculta nada.

Validación registrada con `mem hcd verify`: el canario `TestHCDLens_RepoMissingPathsNoOcultaRutasReales` (`domain/hcd_lens_test.go`) falló antes del cambio y pasa después, y `go test ./domain ./application/usecases ./adapters/primary/cli/hcd ./tests/integration -run "HCD|Lens|Analyze"` pasa, incluida la prueba de HCD-074.
