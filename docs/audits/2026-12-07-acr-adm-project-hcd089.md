# Informe ACR + ADM del proyecto — HCD-089 / v2.67.0 (preparación)

Fecha: 2026-12-07. Revisión auditada: `7c556fa9a7559eab81a3e307a98d3da0a8e4f62d` (HCD-089), con el árbol **sucio**: 7 archivos modificados sin commitear que preparan v2.67.0 (`CHANGELOG.md`, `README.md`, `docs/ARQUITECTURA.md`, `docs/CONFIGURATION.md`, `docs/MANUAL.md`, `docs/README.md`, `version/version.go`). Target congelado con digest compuesto `7feab97cba989417fa90f66561a76d43e0deb208971cbe75035f636387b58a77` (árbol Git + diff de trabajo). Alcance: seguimiento del informe de `01712d9` ([v2.66.6](2026-12-07-acr-adm-project-v2.66.6.md)); el delta son 22 archivos del commit `7c556fa` más esos 7 archivos en disco. ACR: revisión `acr_f6098bc0-d609-4317-b16c-6d3da82ef258`, enlazada a `acr_fd23fd7a-afd3-4f88-a40e-d6f3f141c962`. La auditoría no modificó código de producción ni hizo commits.

## 1. Resumen de salud del código

**Lenguajes / tecnologías detectadas:** producción en Go 1.27 con SQLite/FTS5, MCP y TUI; plugin de OpenCode e instalador en TypeScript/Node; scripts en shell; CI en YAML. Go de prueba, `testdata/`, `specs/`, `docs/`, `hcd/` y `evidence/` no se atribuyen a producción.

**Nivel de riesgo general: ALTO.** Sube respecto al informe anterior por un defecto CONFIRMADO de severidad alta en la nueva superficie HCD-089: los consejos de Git que la ceremonia emite interpolan metadatos editables sin escapar en comandos de shell que las skills proponen ejecutar tras confirmación. No hay fuga de PII o credenciales reproducida ni pérdida de datos, pero el vector alcanza la cadena «documento HCD editable → aviso → agente ejecuta comando» y debe cerrarse antes de aceptar la preparación de v2.67.0.

**Evaluación breve:** la idea de HCD-089 es sólida —solo sugerir, nunca ejecutar git— y las comprobaciones mecánicas están verdes: suites completas, detector de carreras, plugin 68/68 e instalador 24/24. Pero la frontera de confianza del texto sugerido quedó sin tratar: `ProtectHCDField` redacta secretos y quita controles de terminal, no hace *shell-quoting*. Tres sospechas adicionales (redacción documentada pero no aplicada, detección de `Dirty` en renombrados bajo `hcd/` y deduplicación del aviso por clave fija) son de impacto acotado y requieren correcciones pequeñas. Quedan además dos sospechas heredadas de informes anteriores, sin cambios en este delta.

**Resultado:** 4 hallazgos nuevos (**0 críticos, 1 alto, 1 medio, 2 bajos**): 1 CONFIRMADO por ambos revisores, 3 SOSPECHOSOS. ACR: **1 CONFIRMED (HIGH), 3 SUSPECT (1 MEDIUM y 2 LOW), 0 contradicciones, 0 INFO**. Sin correcciones ni rondas de rejuicio: la petición fue de solo análisis y la política de corrección automática exige autorización explícita para un hallazgo HIGH.

### Método ACR y alcance

Revisión de seguimiento `acr_f6098bc0-d609-4317-b16c-6d3da82ef258`, congelada sobre el mismo digest para los dos revisores. Octopus autorizó delegar ambas unidades (`review`, `read_only`, contextos aislados, 18 000 tokens de contexto y 1 000 de salida por revisor). Los dos revisores recibieron el mismo contrato y el mismo conjunto de archivos —22 del commit y 7 modificados— sin compartir sus hallazgos. Independencia efectiva **degraded / same-model**: mismo modelo con contextos separados, registrado así en el ledger. Una ronda inicial, cero rondas de corrección.

- **Revisor A:** A-001 (HIGH, inyección en comandos sugeridos), A-002 (MEDIUM, avisos sin redacción pese a la documentación), A-003 (LOW, `Dirty=true` falso en renombrados bajo `hcd/`).
- **Revisor B:** B-001 (MEDIUM, mismo mecanismo de inyección), B-002 (LOW, aviso único claveado por constante en vez de por rama).
- **Equivalencia:** A-001 y B-001 describen el mismo defecto causal —metadatos de la unidad interpolados en comandos de shell sugeridos— y se clasifican juntos como **C-001 CONFIRMED**, con la severidad mayor de las dos (HIGH). La diferencia de severidad entre revisores no es una contradicción sobre el comportamiento.
- **Hallazgos heredados 448 y 450** de revisiones anteriores no se re-adjudican: `search_index_reconcile.go` y `history_query.go` no cambiaron en este delta. Siguen abiertos como SUSPECT.

**Resultado formal del ledger: ESCALATED.** Un CONFIRMED HIGH permanece sin corregir y la petición no autorizó modificar el código; se escala a decisión humana. El veredicto no autoriza commit, push, merge, despliegue ni publicación.

### Cobertura y validación

| Comprobación | Resultado |
|---|---|
| `go build ./...`, `go vet ./...`, `go mod verify`, `git diff --check` | Pasa |
| `go test ./...` | Pasa; 38 paquetes. Casos de uso 59,3 s, contrato 90,6 s, integración 49,1 s, CLI 23,8 s, `hcdfiles` 6,4 s |
| `go test -race ./domain/... ./application/... ./adapters/secondary/persistence/... ./adapters/secondary/hcdfiles/... ./adapters/primary/cli/...` | Pasa; persistencia 156,8 s, casos de uso 135,0 s, CLI 86,1 s |
| `node --test infrastructure/plugin/opencode/gomemory.test.mjs` | Pasa 68/68 |
| `npm --prefix installer run typecheck` y `npm --prefix installer test` | Pasa; instalador 24/24 |
| `bash -n` sobre `scripts/*.sh` (incluye `hcd089_smoke.sh`) | Pasa |
| Grafo de código (`codegraph_explore`) | Usado para verificar el flujo `CloseCommitAdvice` → `Warnings` → `printText` → skills y la ruta de redacción |
| Escaneo de secretos en el repositorio | 12 coincidencias, todas en fixtures sintéticos de prueba (`ghp_FAKE…`, `ghp_1234…`, `tests/testdata/shield/secret.json`); ninguna credencial real |
| CI: acciones fijadas por SHA, `permissions: contents: read`, `govulncheck` en release | `.github/workflows` no cambió en el delta; sigue vigente la validación previa |
| `govulncheck`, `staticcheck`, `gitleaks`, `semgrep`, `shellcheck` | No disponibles en el host; no instalados |
| CVE actuales, escaneo exhaustivo de secretos, Windows real, agentes remotos, platform worktrees | No ejecutados |

## 2. Hallazgos y fugas detectadas

| ID / origen / ledger | Severidad | Estado ADM / ACR | Problema |
|---|---|---|---|
| H-01 / C-001 / A-001+B-001 | Alta | **CONFIRMADO** / **CONFIRMED** | Inyección de comandos en los consejos `git commit`/`git push` de HCD-089 |
| H-02 / C-002 / A-002 | Media | SOSPECHOSO / SUSPECT | La documentación afirma que redacta los avisos, pero no pasan por `ProtectText` |
| H-03 / C-003 / A-003 | Baja | SOSPECHOSO / SUSPECT | `GitState` marca `Dirty=true` en renombrados dentro de `hcd/` |
| H-04 / C-004 / B-002 | Baja | SOSPECHOSO / SUSPECT | Aviso de rama protegida deduplicado por clave fija, no por rama |

### H-01: inyección de comandos en los consejos de Git de HCD-089

- **Categoría:** Seguridad / inyección de comandos en texto sugerido al agente.
- **Severidad:** Alta. No se ejecuta automáticamente, pero las skills del propio proyecto piden proponer y ejecutar el comando tras confirmación; un metadato editable rompe el contexto shell.
- **Estado:** CONFIRMADO en ADM y **CONFIRMED** en ACR por los dos revisores de forma independiente (A-001 HIGH, B-001 MEDIUM; se conserva la severidad mayor).
- **Ubicación:** `domain/hcd_branch.go:62-63,85-87` (`BranchWarning`, `CloseCommitAdvice`), `domain/hcd_branch.go:29-39` (`SuggestedBranch`), `domain/terminal_text.go:34-36` (`ProtectHCDField`), `application/usecases/hcd.go:493-499,645-653`, `domain/hcd_doc.go:428-434`, `adapters/primary/cli/hcd/execute.go:291,318-320`, `infrastructure/templates/hcd/hcd-close/SKILL.md:29`.
- **Ruta de alcance:** título editado en `hcd/HCD-NNN-*.md` o slug del nombre de archivo → `HCD` lo adopta al leer (`usecases/hcd.go:653`) → `closeAdvice`/`branchWarnings` → `domain.CloseCommitAdvice` / `BranchWarning` → `HCDView.Warnings` → `toResponse` y `printText` → skill `hcd-close` pide ejecutar el comando tras confirmación.
- **Análisis de vulnerabilidad:** `CloseCommitAdvice` construye `git add -A && git commit -m "<typ>(hcd): <ID> <Title>"` y `git push -u origin <branch>` por concatenación directa. `BranchWarning` hace lo propio con `git switch -c <SuggestedBranch>`, donde el slug vuelve sin sanitizar de `SlugFromDocPath`. `ProtectHCDField` solo aplica `ProtectText` (regiones `<private>` y patrones de secretos) y quita controles de terminal: deja `"` , backticks, `$()`, `;` y espacios intactos. Con un título `x";touch${IFS}/tmp/pwned;#`, la sugerencia queda `git commit -m "feat(hcd): HCD-001 x";touch${IFS}/tmp/pwned;#"`; un título cotidiano con comillas dobles ya produce un comando mal formado. El motor no ejecuta git, pero entrega al agente una cadena que parece segura y que el flujo previsto ejecuta.
- **Evidencia:** determinista en fuente. Los cuatro archivos citados muestran la interpolación y la ausencia de *shell-quoting*. Los dos revisores construyeron de forma independiente ejemplos con `touch /tmp/pwned`. La verificación del orquestador con `codegraph_explore` confirmó la cadena completa `CloseCommitAdvice → closeAdvice → Warnings → toResponse/printText → SKILL.md`.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** centralizar el escapado shell y usarlo en los tres comandos; validar el slug antes de formar la rama.

  ```go
  // shellQuote cita un argumento para /bin/sh sin interpretar su contenido.
  func shellQuote(s string) string {
      return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
  }
  ```

  ```go
  func CloseCommitAdvice(u Unit, g GitState, protected []string) string {
      // ...
      title := ProtectHCDField(u.Title)
      branch = ProtectHCDField(branch)
      return "lleva " + u.ID + " al repositorio (propónlo a la persona): " + prefix +
          "`git add -A && git commit -m " + shellQuote(typ+"(hcd): "+u.ID+" "+title) + "`, " +
          "`git push -u origin " + shellQuote(branch) + "` y abre el PR (skill gitlab-release)"
  }
  ```

  En `SuggestedBranch`, rechazar slug con caracteres fuera de `[A-Za-z0-9_-]+` (o normalizarlos) y en `BranchWarning` aplicar `shellQuote` a la rama sugerida.
- **Validación del cierre:** prueba de tabla en `domain/hcd_branch_test.go` con títulos y slugs sintéticos (`x";touch${IFS}/tmp/pwned;#`, backtick, `$(...)`, comilla simple) que compruebe que la sugerencia solo contiene metacaracteres dentro de comillas simples, que un título con comillas dobles normales produce un comando válido y que el slug inválido no llega a `git switch -c`. Canario adicional: ejecutar la sugerencia con `sh -c` sobre un directorio temporal y verificar que no se crea el archivo marcador.

### H-02: la documentación promete redacción que los avisos no aplican

- **Categoría:** Privacidad / coherencia de documentación.
- **Severidad:** Media. Condicionada a que un nombre de rama o título contenga un secreto reconocible o una marca `<private>`; el efecto es exposición del valor en `warnings` y en el contexto del hook.
- **Estado:** SOSPECHOSO en ADM y SUSPECT en ACR (un solo revisor); verificado por inspección determinista en `docs/ARQUITECTURA.md` y en el flujo de avisos, sin reproducción con datos reales.
- **Ubicación:** `docs/ARQUITECTURA.md:232`; `domain/hcd_branch.go:62-65,85-87,93-95`; `adapters/primary/cli/hook_expand.go:489-496`; `adapters/primary/cli/hcd/execute.go:291,318-320`.
- **Ruta de alcance:** `GitState.Branch` desde `git symbolic-ref` (o `.git/HEAD` en el hook) → `BranchWarning`/`HCDProtectedBranchEditWarning` → `HCDView.Warnings` → respuesta CLI o contexto `expand`.
- **Análisis de vulnerabilidad:** `docs/ARQUITECTURA.md:232` afirma que `BranchWarning`, `CloseCommitAdvice` y `HCDNoGitWarning` «redactan los avisos», pero las tres funciones concatenan campos sin `ProtectText`/`RedactPrivate`. `toResponse` copia `v.Warnings` sin transformar y `printText` lo escribe literal; el hook inyecta `HCDProtectedBranchEditWarning(branch)` en el contexto y `expandContextText` solo recorta. Un secreto pegado en un nombre de rama quedaría visible.
- **Evidencia:** contraste entre la afirmación del documento y el código: `ProtectText` existe en `domain/redact.go:274` y no aparece en esta ruta; `ProtectHCDField` se usa en otros campos HCD, no en los avisos.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** construir cada aviso sobre `ProtectHCDField(g.Branch)` y `ProtectHCDField(u.Title)` (además del `shellQuote` de H-01) o, si se decide que el aviso es texto público por definición, corregir la frase de `ARQUITECTURA.md` para no prometer redacción. La primera opción es fail-closed y coherente con el resto del proyecto.
- **Validación del cierre:** prueba con un título y una rama sintéticos que incluyan `<private>SYNTH-TOKEN-0001</private>` y un patrón `ghp_SYNTH…`; comprobar que ninguno aparece en `warnings` ni en el contexto del hook, y actualizar el test de documentación que cita la afirmación.

### H-03: falso `Dirty=true` en renombrados dentro de `hcd/`

- **Categoría:** Corrección / detección de cambios.
- **Severidad:** Baja. Produce un consejo innecesario de `git stash`; no hay pérdida de datos ni ejecución automática.
- **Estado:** SOSPECHOSO en ADM y SUSPECT en ACR (un solo revisor); determinista por inspección del formato `--porcelain -z`.
- **Ubicación:** `adapters/secondary/hcdfiles/workspace.go:275-289`; consumidor `domain/hcd_branch.go:64-65`.
- **Ruta de alcance:** `GitState(ctx)` → `git status --porcelain -z --untracked-files=all` → bucle `splitZ` → `st.Dirty` → aviso «hay cambios sin guardar fuera de hcd/».
- **Análisis de vulnerabilidad:** para un renombrado, `--porcelain -z` emite dos registros: `R  ruta/nueva\0ruta/antigua\0`. El bucle descarta el primero si está bajo `hcd/`, pero el segundo no trae prefijo XY: `rec[3:]` recorta tres caracteres de la ruta antigua y el `strings.HasPrefix(p, "hcd/")` falla, por lo que se marca `Dirty=true` aunque todo el cambio esté dentro de `hcd/`. El aviso sugiere apartar cambios que no existen fuera de la carpeta de la ceremonia.
- **Evidencia:** `workspace.go:283-287` y la estructura de registros de `git status --porcelain -z`; la prueba `workspace_hcd089_test.go` cubre cambios simples, no renombrados.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** emparejar los registros `R`/`C` con su segundo campo antes de decidir; por ejemplo, al ver `XY` con `R` o `C`, consumir el siguiente registro como origen y evaluar ambos contra `hcd/`.
- **Validación del cierre:** prueba que alimente `GitState` con un `Workspace` cuyo `git` simulado devuelva `R  hcd/nuevo\0hcd/antiguo\0` y exija `Dirty=false`; y el caso `R  main.go\0main-old.go\0` exija `Dirty=true`.

### H-04: aviso de rama protegida deduplicado por clave fija

- **Categoría:** Coherencia conductual / deduplicación.
- **Severidad:** Baja. El aviso se emite una sola vez por sesión, pero su texto nombra la rama; al cambiar de rama protegida el aviso suppressado queda desactualizado.
- **Estado:** SOSPECHOSO en ADM y SUSPECT en ACR (un solo revisor); confianza media.
- **Ubicación:** `adapters/primary/cli/hook_expand.go:489-493,580-623`; `adapters/primary/cli/hook_expand_state.go:85-103`; `domain/hcd_branch.go:92-96`.
- **Ruta de alcance:** hook `pre-tool` de edición → `hcdEditOnProtectedBranch` → `gitHeadBranch` → `expandEpisodeClaim(root, sid, "hcd:protected-branch")` → `HCDProtectedBranchEditWarning(branch)`.
- **Análisis de vulnerabilidad:** la clave `hcd:protected-branch` es constante; `episodeHasKey` la considera emitida para toda la sesión. Si la sesión pasa de `main` a otra rama protegida, o si antes se emitió el aviso en contexto no protegido, no se avisa de la nueva rama aunque el mensaje incluya su nombre.
- **Evidencia:** `hook_expand.go:492` usa la clave fija; `hook_expand_state.go:85-103` la marca permanentemente; `HCDProtectedBranchEditWarning` interpola la rama concreta.
- **Código corregido (seguro y defensivo; propuesto, no aplicado):** derivar la clave de la rama, por ejemplo `"hcd:protected-branch:" + branch`, manteniendo el comportamiento de «una vez por rama por sesión».
- **Validación del cierre:** prueba con el mismo `sid` y dos ramas protegidas distintas que compruebe dos avisos, cada uno con su rama; y que repetir la edición en la misma rama no emite un tercero.

### Hallazgos heredados que siguen abiertos

| ID | Severidad | Estado | Ubicación | Nota |
|---|---|---|---|---|
| 448 (antes H-02 del informe v2.66.6) | Media | SOSPECHOSO | `adapters/secondary/persistence/search_index_reconcile.go:93-102` | La reparación FTS5 no fusiona segmentos; el texto antiguo queda físicamente en la base. Archivo sin cambios en este delta. |
| 450 (antes H-03 del informe v2.66.6) | Baja | SOSPECHOSO | `application/usecases/history_query.go:47-49` | `HistoryQuery.List` usa `context.Background()`, sin propagar la cancelación del cliente. Archivo sin cambios en este delta. |

## 3. Recomendaciones de resiliencia

1. **Cerrar H-01 antes de liberar v2.67.0:** centralizar el *shell-quoting* en un helper de `domain` y usarlo en `git commit -m`, `git push -u origin` y `git switch -c`; validar el slug de `SlugFromDocPath`. El texto sugerido es una frontera de confianza, no una cadena de presentación.
2. **Aplicar la redacción que la documentación ya promete (H-02):** todas las rutas de `Warnings` y del contexto `expand` deben pasar por `ProtectText`; un test de documento puede evitar que la afirmación vuelva a quedar huérfana.
3. **Parsear `--porcelain -z` con sus registros pareados (H-03):** los formatos con `R`/`C` tienen dos rutas; tratarlas como registros independientes introduce falsos positivos.
4. **Clave de deduplicación con identidad (H-04):** si el mensaje incluye la rama, la clave debe incluirla; «una vez por sesión» es demasiado grueso para un valor que cambia dentro de la sesión.
5. **Fijar los cierres con canarios ejecutables:** los cuatro hallazgos tienen prueba propuesta; conviene que cada corrección llegue con su test antes de cerrarla, como se hizo con el doctor en `v2.66.6`.
6. **Ampliar las comprobaciones mecánicas en CI:** `gitleaks`/`semgrep`/`shellcheck` junto al `govulncheck` de release, y repetir la verificación en Windows real y con agentes remotos; las suites verdes no cubren la inyección en texto sugerido ni esas plataformas.

## 4. Veredictos y límites

**ACR, veredicto ESCALATED.** Objetivo `7c556fa` con árbol sucio, digest compuesto `7feab97c…`, dos revisores sobre el mismo target, independencia `degraded: same-model`, una ronda inicial, 1 CONFIRMED HIGH, 3 SUSPECT, 0 contradicciones y 0 correcciones. El defecto confirmado permanece abierto porque la petición fue de solo análisis: se escala a la persona para decidir si autoriza la corrección. El veredicto no autoriza commit, push, merge, despliegue ni publicación.

**ADM, riesgo ALTO** para el estado auditado: un hallazgo alto confirmado con ruta de ejecución real, un medio y dos bajos sospechosos, más dos sospechas heredadas abiertas; cero fugas de PII o credenciales reproducidas y cero pérdidas de datos. La preparación de v2.67.0 en el árbol de trabajo no incluye el cierre de H-01.

Esta revisión no garantiza ausencia de otros defectos, no cubre exhaustivamente todas las escrituras ni las 2 073 rutas del proyecto, no valida instalaciones remotas ni la plataforma Windows real, y no autoriza commit, push, merge, despliegue ni publicación.
