# Informe ACR + ADM — gomemory v2.71.0

**Fecha:** 2026-12-11
**Revisión auditada:** `6b70d9d68f3ec9940cd345b147f5e7b3f77d5b12` (merge de `release-v2.71.0`), árbol limpio.
**Target congelado:** diff `d333ccd55f718c92315c9bcb189ce5dd7beb22c3..6b70d9d68f3ec9940cd345b147f5e7b3f77d5b12`, digest `d8cf092c61f7907fc96cca9348ac9a0761d9233864d393f5437f2038d18f221b`.
**Alcance:** 39 archivos, +1230/−89. Superficies de producción del delta (hooks de agy y Claude, wiring de instalación, plantillas i18n, ayuda de planes) y sus tests. Se excluyó documentación salvo comprobación de versión/enlaces. No se modificó código: revisión de solo lectura, sin autorización de corrección.
**Ledger ACR:** `acr_1ce363e0-e1ee-4bda-8ff2-7a930e0ef129`.

---

## Parte A — Revisión Adversarial por Consenso (ACR)

| Campo | Valor |
|---|---|
| Target | Diff `d333ccd..6b70d9d`, digest `d8cf092c…f221b` |
| Independencia | **DEGRADED** — dos sesiones aisladas, mismo modelo (`hy4-flash-free`). No se reclama diversidad de modelos. |
| Rondas | 1 revisión inicial, 0 rondas de corrección (sin autorización de escritura) |
| Revisores | A y B, contra el mismo target congelado, sin acceso cruzado a hallazgos |
| CONFIRMED | 0 |
| SUSPECT | 4 (C-001 A-001, C-002 B-001, C-003 B-002, C-004 B-003) |
| CONTRADICTION | 0 |
| INFO | 0 |
| Correcciones / re-juicio | Ninguna (fuera de autorización) |

Ningún revisor encontró un defecto idéntico al del otro: los cuatro hallazgos son de fuente única y, por el protocolo ACR, permanecen **SUSPECT**. No hay contradicciones materiales ni hallazgos CRITICAL/HIGH confirmados.

**VEREDICTO ACR: APPROVED.** `APPROVED` significa únicamente que el target satisfizo este protocolo de revisión; no autoriza commit, merge, publicación ni despliegue, y no convierte los SUSPECT en defectos confirmados por consenso.

> Nota de umbrales: la Parte B (ADM) marca los mismos cuatro puntos como `CONFIRMADO` porque el auditor verificó directamente el código y la ruta de alcance. No hay conflicto: ACR exige corroboración entre dos revisores independientes; ADM admite demostración determinista por el auditor.

---

## Parte B — Auditoría Defensiva Multilenguaje (ADM)

### 1. Resumen de salud del código

- **Lenguajes / tecnologías detectadas:** Go 1.27.4 (producción y tests), HTML (guías en `docs/`), JSON y plantillas `.tmpl` (i18n ES/EN), Markdown (HCD, CHANGELOG, manuales), YAML (CI, fuera del delta).
- **Nivel de riesgo general:** **BAJO**. No hay fugas de credenciales/PII, inyecciones por concatenación, escrituras inseguras ni errores tragados en las superficies nuevas. Los cuatro hallazgos son de integridad local, ruido de contexto y observabilidad, con impacto acotado.
- **Evaluación:** el delta está bien acotado y conserva las convenciones del proyecto: escritura atómica con permisos `0o600/0o700`, timeouts en los comandos externos, i18n por catálogo en el código nuevo, marcadores «una vez por sesión» y tests de contrato extremo a extremo para los hooks de agy. La compuerta HCD del primer prompt (C-001 de la revisión anterior) quedó corregida y no reaparece. Los puntos débiles están en los bordes de detección (regex de `/plan`), en la deduplicación de avisos y en que el `doctor` no revalidó el matcher que el instalador sí cambia.
- **Resultado:** 4 hallazgos (0 críticos, 0 altos, 1 medio, 3 bajos). Inspección dirigida al delta indicado; no garantiza ausencia de defectos en el resto del repositorio ni en ejecución real de agy.

**Cobertura y validación**

| Comprobación | Resultado |
|---|---|
| `git rev-parse HEAD` y `git status --porcelain` | Pasa — `6b70d9d…`, árbol limpio |
| `git diff --check d333ccd..6b70d9d` | Pasa — sin errores de whitespace |
| `go vet ./...` | Pasa — sin salida |
| `go test ./...` | Pasa — todos los paquetes en verde (cli, setup, usecases, contract, integration) |
| `go test -race ./adapters/primary/cli/... ./adapters/primary/setup/...` | Pasa — sin carreras |
| Tests enfocados HCD-099/HCD-100 y contrato agy (revisores A y B) | Pasa |
| Verificación determinista del regex `agyPlanCommand` (revisor B) | Pasa — sustenta H-01 |
| Trazas de código con `codegraph_explore` para los 4 hallazgos | Pasa — evidencia verificada por el auditor |
| Búsqueda de secretos en el delta | Pasa — sin credenciales reales; los patrones `AKIA…`/`ghp_…` del repo son fixtures sintéticos en tests preexistentes, fuera del diff |
| Consistencia de versión y enlaces de guías v2.71 | Pasa — referencias v2.70 restantes son históricas y correctas |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | **No disponibles** en el host; no se instalaron |
| Reproducción en sesión real de agy 1.5.x | **No disponible**; evidencia estática y de contrato |

### 2. Hallazgos y fugas detectadas

| ID | Severidad | Estado | Problema |
|---|---|---|---|
| H-01 | Media | CONFIRMADO | El detector de `/plan` en agy coincide con menciones incidentales y rutas, consume el documento de plan y agota el marcador de la sesión |
| H-02 | Baja | CONFIRMADO | Múltiples `ask_question` en un turno encolan copias duplicadas del aviso DECISIONES |
| H-03 | Baja | CONFIRMADO | El párrafo HCD nuevo de las instrucciones MCP está hardcodeado en español para clientes en inglés |
| H-04 | Baja | CONFIRMADO | `mem doctor` marca agy como OK con un matcher antiguo sin `ask_question`, sin ofrecer remedio |

#### H-01 — Falso positivo en la detección de `/plan` agota la entrega única

- **Categoría:** Error lógico / integridad de estado de sesión
- **Severidad:** Media · **Estado:** CONFIRMADO (ACR: C-002 SUSPECT, fuente B)
- **Ubicación:** `adapters/primary/cli/hook_agy.go:304` y `:250-252`; consumo en `cmd_hook.go:1575-1596`
- **Ruta de alcance:** primer prompt de agy → `mem hook agy PreInvocation` → `user-prompt-submit` con `permission_mode=plan` inyectado → `planEntryFromPromptFor` → documento de plan + marcador `.plan-entered-emitted`.
- **Análisis:** el patrón `(?i)(?:^|\s)/(?:plan|grill-me)(?:$|\s|[,.:;?!])` acepta `.` como delimitador y reconoce el comando en cualquier posición. Un prompt que solo cita `/plan.md`, `/plan.txt` o «no uses /plan aquí» activa el modo plan. `planEntryFromPromptFor` solo comprueba `permission_mode == "plan"` y reclama el marcador; el documento completo se entrega y la entrega «una vez por sesión» se consume. Cuando la persona pide realmente un plan, recibe el recordatorio corto en lugar del método.
- **Evidencia:** patrón verificado de forma determinista (revisor B): `/plan.md`, `/plan.txt`, `mira /grill-me.txt` y `no uses /plan aquí` coinciden; `explica /planning` y `haz un plan` no. Verificado por el auditor: `hook_agy.go:250-252` fija `permission_mode`; `codex_plan_signal.go:55-57` conserva el payload para agy; `cmd_hook.go:1575-1596` exige solo ese campo y llama a `claimPlanEntryMarker`.
- **Código corregido propuesto (no aplicado):** exigir que el comando esté en posición de entrada y quitar los delimitadores de puntuación que confunden rutas con comandos:
  ```go
  // agyPlanCommand reconoce /plan (o /grill-me) como comando inicial del
  // prompt, no como mención incidental ni como ruta /plan.md (H-01).
  var agyPlanCommand = regexp.MustCompile(`(?i)^\s*/(?:plan|grill-me)(?:$|\s)`)
  ```
- **Validación del cierre:** ampliar `hcd099_agy_test.go` y `tests/contract/hcd099_agy_hook_test.go`: `/plan`, ` /plan ` y `/grill-me ahora` → `permission_mode=plan`; `/plan.md`, `no uses /plan aquí`, `lee /grill-me.txt` → sin modo plan y marcador intacto. El test debe fallar con el regex actual.

#### H-02 — Aviso DECISIONES duplicado por cada `ask_question`

- **Categoría:** Calidad de inyección / ruido de contexto
- **Severidad:** Baja · **Estado:** CONFIRMADO (ACR: C-003 SUSPECT, fuente B)
- **Ubicación:** `adapters/primary/cli/hook_agy.go:268-274` y `:460-471`
- **Ruta de alcance:** turno de agy con varias llamadas `ask_question` → `PreToolUse` → `nudge --only=decision` → cola `.agy-pending-*` → siguiente `PreInvocation` inyecta todas las copias.
- **Análisis:** cada `ask_question` encola el mismo texto; `agyPendingStore.push` usa `O_APPEND` sin deduplicar y `renderAgyResponse` une los textos con saltos dobles. El contexto inyectado se llena de avisos repetidos.
- **Evidencia:** `hook_agy.go:268-274` produce un `nudge --only=decision` por evento; `push` (`:460-471`) hace `O_APPEND` de `text + agyPendingSep`; `pop`/`renderAgyResponse` concatenan sin filtrar. Sin marca de «ya avisado» en la conversación.
- **Código corregido propuesto (no aplicado):** deduplicar en `push` antes de anexar, conservando el resto de la cola:
  ```go
  if raw, err := os.ReadFile(p); err == nil {
      for _, prev := range strings.Split(strings.TrimSuffix(string(raw), agyPendingSep), agyPendingSep) {
          if prev == text {
              return // el mismo aviso ya está en cola
          }
      }
  }
  f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
  ```
- **Validación del cierre:** test con dos `ask_question` seguidos: el siguiente `PreInvocation` debe contener una sola cadena «DECISIONES». Falla con la implementación actual.

#### H-03 — Regla HCD nueva hardcodeada en español en instrucciones MCP

- **Categoría:** i18n / hardcoding
- **Severidad:** Baja · **Estado:** CONFIRMADO (ACR: C-004 SUSPECT, fuente B)
- **Ubicación:** `adapters/primary/cli/cmd_install.go:640` y `:679-682`; asignación en `cmd_mcp.go:116`
- **Ruta de alcance:** cliente MCP con `language=en` → `initialize` → `newMCPServer` → `Instructions: buildIntegrationBlock()` → regla «Unidades HCD» en español.
- **Análisis:** `buildIntegrationBlock()` no recibe idioma y el párrafo nuevo está escrito literalmente en español. El mismo contenido sí existe traducido en `locales/en/get_context.md.tmpl`, de modo que el cliente recibe el protocolo en inglés y esa regla concreta en español. No es fuga de datos ni fallo funcional; degrada la coherencia del contrato bilingüe (HCD-056).
- **Evidencia:** verificado por el auditor con `codegraph_explore`: `cmd_install.go:640` sin parámetro de idioma; líneas 679-682 en español; `cmd_mcp.go:116` asigna sin consultar `SettingsRepo`; `hints_i18n.go:4` expone `ResolveHint(lang, key)` y los catálogos ya tienen entradas para ES/EN.
- **Código corregido propuesto (no aplicado):** usar el patrón de catálogo del propio proyecto:
  ```go
  func buildIntegrationBlock(lang string) string {
      // ...
      "### Unidades HCD",
      ResolveHint(lang, "hcd_unity"),
      // ...
  }
  ```
  añadir `hcd_unity` en `locales/{es,en}/messages.json` y pasar el idioma configurado desde `newMCPServer` (mismo Patrón que `planEntryDocument` con `SettingsRepo.Read(...).Language`).
- **Validación del cierre:** `TestMCPInitialize_EntregaPoliticaCanonica` con `language=en`: las instrucciones no deben contener «Antes de cambiar código, ejecuta» y sí la cadena inglesa; con `language=es`, lo contrario.

#### H-04 — `mem doctor` no detecta un matcher de agy desactualizado

- **Categoría:** Observabilidad / wiring
- **Severidad:** Baja · **Estado:** CONFIRMADO (ACR: C-001 SUSPECT, fuente A)
- **Ubicación:** `adapters/primary/setup/agy_setup.go:227-247` (con `agyToolMatcher` en `:24` y `:43`)
- **Ruta de alcance:** usuario actualiza el binario a v2.71.0 sin re-ejecutar `mem install --agents agy` / `mem setup-mcp --agents agy --scope global` → `mem doctor` → canal `agy` en `OK` → en sesión real, `ask_question` no coincide con el matcher antiguo → nunca se emite el aviso de decisiones.
- **Análisis:** el instalador añade `ask_question` al matcher de `PreToolUse`, pero `InspectAgyEntry` solo verifica la presencia del grupo, de `hook agy PreInvocation` y de la serie de versión. `agyExpandWired` sí deriva los matchers requeridos, pero solo se consume desde `mem expand status`, no desde el `doctor`. La nueva funcionalidad queda inactiva sin que el diagnóstico lo diga. El CHANGELOG documenta el comando de aplicación, así que el producto no se actualiza solo; el problema es la falta de aviso, no la instalación.
- **Evidencia:** verificado por el auditor: `agy_setup.go:24` incluye `ask_question`; `InspectAgyEntry` (`:227-247`) no inspecciona matchers; `expand_wiring.go:45-79` comprueba cada herramienta derivada de `agyLifecycleGroup` y solo es llamado por `cmd_expand.go:150`.
- **Código corregido propuesto (no aplicado):** añadir un caso antes de `default:` en `InspectAgyEntry`:
  ```go
  case !agyMatcherInstalled(path, "ask_question"):
      ch.State = domain.StateOutdated
      ch.Detail = "hooks.json sin ask_question en PreToolUse; reaplica con mem setup-mcp --agents agy --scope global"
  ```
  con un helper que lea `hooks.json` y compruebe los `matcher` de `gomemory-lifecycle` → `PreToolUse`, reutilizando la lógica de `agyEventHasHook`.
- **Validación del cierre:** fixture con matcher v2.70.x → `doctor` devuelve `outdated` con remedio; fixture con `ask_question` → `OK`. Los tests de `hcd015_agy_test.go` / `hcd088_agy_version_test.go` deben ampliarse; el actual `default: OK` falla el primer caso.

### 3. Recomendaciones de resiliencia

1. **Fijar la entrada de comandos, no su mención:** para señales de modo (`/plan`, `/grill-me`) derivadas del prompt, exigir posición de comando y delimitadores de espacio; los delimitadores de puntuación (`.,:;`) son adecuados para prosa, no para rutas.
2. **Deduplicar avisos en la cola:** toda cola persistente de recordatorios (`agyPendingStore`) debe comparar el texto antes de anexar; el coste es una lectura y evita saturar el presupuesto de contexto inyectado.
3. **Cerrar la lista de comprobación del instalador:** el mismo contrato que usa `agyExpandWired` para decidir si el wiring está completo debe alimentar `mem doctor`. Hoy dos comandos disienten sobre qué significa «agy instalado correctamente».
4. **I18n por catálogo sin excepciones:** cualquier texto nuevo que llegue al protocolo MCP debe resolverse con `ResolveHint` y una clave en `messages.json` ES/EN; `buildIntegrationBlock` debería tomar `lang` como parámetro para hacer imposible el hardcoding.
5. **Regresiones a añadir en CI:** los cuatro cierres propuestos son tests deterministas y baratos; fijarlos en `hcd099_agy_test.go`, `tests/contract/hcd099_agy_hook_test.go`, `cmd_install_protocol_test.go` y `hcd015_agy_test.go` respectivamente.
6. **Herramientas pendientes:** al disponer de `govulncheck`, `staticcheck` y `gitleaks`, ejecutarlos sobre este mismo revisionado para completar la cobertura de cadena de suministro.

---

## Límites y estado final

- Auditoría **dirigida al delta congelado**; no cubre el resto del repositorio ni una sesión real de agy 1.5.x.
- No se aplicaron correcciones: el usuario pidió revisión e informe, no arreglo. Las propuestas de código son borradores mínimos para su revisión.
- `APPROVED` del ACR no autoriza publicación ni despliegue; los cuatro SUSPECT requieren corroboración de un segundo revisor independiente (o ejecución de los tests propuestos) antes de considerarlos CONFIRMED por consenso.
