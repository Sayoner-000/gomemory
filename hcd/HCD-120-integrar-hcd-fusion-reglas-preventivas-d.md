# Integrar /hcd-fusion: reglas preventivas de diseño y revisión thermo-nuclear antes del cierre

ID: HCD-120
Tipo: evolution
Carril: full
Motivo: Carril completo pedido por la persona; decisiones interdependientes: origen del texto, activación en vía rápida y puerta futura en el motor

## Intención
Integrar /hcd-fusion en HCD: reglas preventivas de diseño mantenible en la constitución y el Playbook, y una revisión thermo-nuclear del diff de la unidad tras el último verde y antes de verify --stale y close, instalada por mem.


## Alcance
Incluido: §16.1 «Diseño mantenible» en la constitución; reglas HCD-QUALITY y fila de Guardrails en el Playbook; skill hcd-fusion (diff de la unidad, mem hcd impact, bloqueos presuntos, señales de activación en vía rápida); registro en la instalación de skills HCD; enlaces en hcd, hcd-verify, hcd-close y hcd-define; huellas de ambas plantillas en domain/seed.go (la anterior pasa a PreviousDefaultSHA256) y constitución 2.3.0; pruebas de contrato.
Hogar canónico: plantillas en infrastructure/templates/ (constitución, Playbook y skills HCD); instalación por HCDSkillNames e InstallAgentSkill; sin código nuevo en el motor.
Riesgo aceptado: cambiar las plantillas cambia las huellas de normas en cuanto un binario nuevo actualiza la semilla fijada; el binario nuevo no se instala antes del cierre de HCD-120 y, si ocurre, la definición se vuelve a aprobar (NORMS-CHANGED). Las demás unidades activas reciben el mismo aviso al actualizar.
Excluido: Puerta en el motor (FusionSatisfied en domain/hcd_stage.go) y cambios de Stage(); piloto en 3 unidades posteriores; réplicas en pi-gomemory; modificar la skill de terceros en ~/.agents/skills.

## ¿Qué pasa si no lo hacemos?
La ceremonia sigue comprobando que el código funciona (rojo → verde, evidencia vigente, `analyze`) pero no que sea mantenible: las reglas HCD-SOLID-* y HCD-CLEAN-02/04 del Playbook declaran `Comprobación: review` y ningún paso ejecuta esa revisión. La deuda de código generado por IA se acumula y se paga en bloque, como en HCD-113..HCD-117 (archivos >1000 LOC, globales mutables, casts, mapeos espejo), que costaron cinco unidades técnicas y una ronda ACR+ADM (memorias 2680–2690).

## Alternativa más barata
Solo añadir las reglas a la constitución (§16.1) sin skill ni paso: cuesta una edición, pero repite el problema actual de las reglas `review` que nadie revisa. Otra opción barata es invocar a mano la skill thermo-nuclear existente; no está gestionada por gomemory, tiene `disable-model-invocation: true` (el agente no puede invocarla) y revisa la rama entera, no el diff de la unidad. Se descartan ambas como solución única; la constitución se conserva como capa preventiva dentro de esta unidad.

## Historias
### US1. Reglas preventivas de diseño mantenible
Como persona que implementa con agentes de IA, quiero que la constitución y el Playbook declaren las reglas de diseño mantenible, para que el agente las aplique mientras escribe y no solo al revisar.
- C-01: Dada la plantilla embebida `infrastructure/templates/speckit-constitution-gen.md` (la que siembra `mem constitution` en proyectos sin editar), cuando se lee la §16.1 «Diseño mantenible», entonces enumera las 7 reglas: umbral de 1000 líneas por archivo, sin condicionales ad hoc en flujos compartidos, sin envoltorios que solo añaden indirección, sin casts ni opcionales que oculten invariantes, lógica en su capa canónica y reutilizando utilidades existentes, actualizaciones atómicas y simplificar antes que redistribuir complejidad.
- C-02: Dada la plantilla embebida `infrastructure/templates/hcd/hcd-playbook.md`, cuando se lee, entonces contiene HCD-QUALITY-01..07 con Descripción, Ámbito, Comprobación y Evidencia, y una fila de Guardrails que remite a §16.1.

### US2. Skill /hcd-fusion instalada
Como persona que cierra unidades HCD, quiero una revisión estricta de mantenibilidad sobre el diff de la unidad, para detectar la deuda antes de integrarla en la rama base.
- C-03: Dado `mem setup` con los agentes presentes, cuando se instalan las skills HCD, entonces `hcd-fusion/SKILL.md` (frontmatter `name: hcd-fusion`) queda en el directorio de skills de cada agente soportado (Claude, Codex, OpenCode y agy) y OpenCode recibe además su comando `commands/hcd-fusion.md`, igual que las demás skills HCD.
- C-04: Dada la skill `hcd-fusion`, cuando se lee, entonces acota la revisión al diff de la unidad, usa `mem hcd impact`, enumera los bloqueos presuntos, define la salida (cada hallazgo aceptado es una tarea nueva en el Checklist vía `/hcd-tasks`, que no invalida la aprobación; o un rechazo justificado), fija las señales que la activan en vía rápida (un archivo cruza 1000 líneas, `mem hcd impact --cycles` reporta un ciclo nuevo o el diff añade más de 300 líneas de código de producción) y escribe su informe en la sección «## Fusión» del documento citando `work_revision` y huella.
- C-08: Dada la skill `hcd-fusion`, cuando se lee, entonces es agnóstica del agente: solo usa el motor `mem` y la lectura o el grafo nativos del harness, sin nombrar herramientas, rutas ni comandos propios de un único agente.

### US3. Momento único en la ceremonia
Como agente que ejecuta HCD, quiero que las skills `hcd`, `hcd-verify`, `hcd-close` y `hcd-define` indiquen cuándo y cómo entra `/hcd-fusion`, para no revalidar dos veces ni cerrar sin revisión.
- C-05: Dadas `hcd` y `hcd-verify`, cuando todas las tareas tienen su verde, entonces indican ejecutar `/hcd-fusion` antes de `mem hcd verify --stale`.
- C-06: Dada `hcd-close`, cuando se va a pedir la aprobación del cierre, entonces exige que la sección «## Fusión» cite la `work_revision` vigente (informe o omisión con motivo) y, si no coincide, remite a `/hcd-fusion`.
- C-07: Dada `hcd-define`, cuando la unidad es `feature` o `evolution`, entonces propone la línea opcional «Hogar canónico:» dentro de Alcance; y dado un documento con o sin esa línea, cuando `ParseUnitDoc` lo lee, entonces no aparece ningún `pending_check` nuevo.

## Aclaraciones
- [x] Q1. Origen del texto de hcd-fusion: ¿copiar la skill thermo-nuclear-code-quality-review (licencia y procedencia desconocidas) o redactarla desde cero en español con el mismo criterio? → Redactarla desde cero en español: mismo criterio (umbral 1000 líneas, sin ramas ad hoc, capa canónica, atomicidad, simplificación tipo code judo) con texto propio y agnóstico del agente; sin copiar la skill thermo-nuclear
- [x] Q2. ¿Dónde queda el informe de fusión sin puerta en el motor: sección «## Fusión» del documento (fuera de las revisiones, cita work_revision), solo memoria, o evidencia manual de una tarea? → Sección «## Fusión» en el documento de la unidad: fuera de definitionSections y workSections, cita work_revision y huella; hcd-close compara la revisión citada con la vigente
- [x] Q3. ¿La réplica de hcd-fusion en pi-gomemory entra en esta unidad o queda como seguimiento en su repositorio? → Seguimiento en pi-gomemory: HCD-120 deja la plantilla canónica en gomemory y la réplica para Pi se sincroniza en su repositorio con su propio PR y release

## Slices
### VS-01. Normas preventivas de diseño mantenible vigentes en las plantillas sembradas
Tareas: 1, 2, 8
Criterios: C-01, C-02

### VS-02. Skill /hcd-fusion agnóstica instalada en los cuatro agentes
Tareas: 3, 4
Criterios: C-03, C-04, C-08

### VS-03. Ceremonia HCD que ubica la fusión antes de --stale y la exige al cerrar
Tareas: 5, 6, 7, 9
Criterios: C-05, C-06, C-07

## Checklist
- [x] 1. Redactar la §16.1 «Diseño mantenible» en infrastructure/templates/speckit-constitution-gen.md con las 7 reglas y subir la cabecera a la versión 2.3.0 → go test ./tests/contract/ -run 'TestHCDFusion/constitucion' -count=1
- [x] 2. Añadir las reglas HCD-QUALITY-01..07 y su fila de Guardrails en infrastructure/templates/hcd/hcd-playbook.md → go test ./tests/contract/ -run 'TestHCDFusion/playbook' -count=1
- [x] 3. Crear infrastructure/templates/hcd/hcd-fusion/SKILL.md con revisión del diff de la unidad, uso de mem hcd impact, bloqueos presuntos, salida en tareas nuevas o rechazo justificado y señales de activación en vía rápida → go test ./tests/contract/ -run 'TestHCDFusion/skill' -count=1
- [x] 4. Registrar hcd-fusion en HCDSkillNames (adapters/primary/setup/hcd_skills_setup.go), crear infrastructure/templates/hcd/commands/hcd-fusion.md y actualizar las listas fijas de las pruebas de setup y contrato, con una prueba que instale hcd-fusion en Claude, Codex, OpenCode y agy y su comando de OpenCode → go test ./adapters/primary/setup/ -run 'HCDSkill|HCDFusion' -count=1
- [x] 5. Enlazar /hcd-fusion en hcd/SKILL.md y en el paso 1 de hcd-verify: tras el último verde, fusión justo antes de verify --stale → go test ./tests/contract/ -run 'TestHCDFusion/ceremonia' -count=1
- [x] 6. Exigir en hcd-close (paso 1) el informe de fusión vigente o la omisión registrada con motivo → go test ./tests/contract/ -run 'TestHCDFusion/cierre' -count=1
- [x] 7. Añadir en hcd-define la línea opcional «Hogar canónico» solo para feature y evolution, sin nuevos pending_checks → go test ./tests/contract/ -run 'TestHCDFusion/define' -count=1
- [x] 8. Registrar en domain/seed.go las huellas nuevas de la constitución y el Playbook, pasando las anteriores a PreviousDefaultSHA256 y actualizando el comentario de versión → go test ./domain/ -run 'TestPinnedDocs' -count=1
- [x] 9. Ejecutar la regresión de contratos y de setup afectados por las plantillas HCD → go test ./tests/contract/... ./adapters/primary/setup/... ./domain/... -count=1

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-20 06:08 -05:00 · tarea 5 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/ceremonia' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/ceremonia (0.00s)
              hcd120_fusion_test.go:67: falta "/hcd-fusion"
              hcd120_fusion_test.go:73: el paso 1 de hcd-verify debe pedir /hcd-fusion antes de --stale (fusión=-1, stale=1372)
      FAIL
      FAIL	mem/tests/contract	0.313s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 7 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/define' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/define (0.00s)
              hcd120_fusion_test.go:90: falta "Hogar canónico:"
              hcd120_fusion_test.go:90: falta "/hcd-fusion"
      FAIL
      FAIL	mem/tests/contract	0.307s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 6 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/cierre' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/cierre (0.00s)
              hcd120_fusion_test.go:78: falta "## Fusión"
              hcd120_fusion_test.go:78: falta "/hcd-fusion"
              hcd120_fusion_test.go:78: falta "omisión"
      FAIL
      FAIL	mem/tests/contract	0.302s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 3 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/skill' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/skill (0.00s)
              hcd120_fusion_test.go:53: open ../../infrastructure/templates/hcd/hcd-fusion/SKILL.md: no such file or directory
      FAIL
      FAIL	mem/tests/contract	0.309s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 2 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/playbook' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/playbook (0.00s)
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-01.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-02.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-03.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-04.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-05.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-06.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-07.
              hcd120_fusion_test.go:49: falta "| §16.1 | HCD-QUALITY-01–07 |"
      FAIL
      FAIL	mem/tests/contract	0.307s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/constitucion' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/constitucion (0.00s)
              hcd120_fusion_test.go:26: falta "**Versión:** 2.3.0"
              hcd120_fusion_test.go:26: falta "§16.1: diseño mantenible"
              hcd120_fusion_test.go:29: falta la §16.1 «Diseño mantenible»
      FAIL
      FAIL	mem/tests/contract	0.316s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 2 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/playbook' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/playbook (0.00s)
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-01.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-02.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-03.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-04.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-05.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-06.
              hcd120_fusion_test.go:43: falta ### HCD-QUALITY-07.
              hcd120_fusion_test.go:49: falta "| §16.1 | HCD-QUALITY-01–07 |"
      FAIL
      FAIL	mem/tests/contract	0.336s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 3 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/skill' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/skill (0.00s)
              hcd120_fusion_test.go:53: open ../../infrastructure/templates/hcd/hcd-fusion/SKILL.md: no such file or directory
      FAIL
      FAIL	mem/tests/contract	0.328s
      FAIL
- 2026-12-20 06:08 -05:00 · tarea 5 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/ceremonia' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/ceremonia (0.00s)
              hcd120_fusion_test.go:67: falta "/hcd-fusion"
              hcd120_fusion_test.go:73: el paso 1 de hcd-verify debe pedir /hcd-fusion antes de --stale (fusión=-1, stale=1372)
      FAIL
      FAIL	mem/tests/contract	0.335s
      FAIL
- 2026-12-20 06:09 -05:00 · tarea 6 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/cierre' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/cierre (0.00s)
              hcd120_fusion_test.go:78: falta "## Fusión"
              hcd120_fusion_test.go:78: falta "/hcd-fusion"
              hcd120_fusion_test.go:78: falta "omisión"
      FAIL
      FAIL	mem/tests/contract	0.327s
      FAIL
- 2026-12-20 06:09 -05:00 · tarea 7 · rojo observado · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/define' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/define (0.00s)
              hcd120_fusion_test.go:90: falta "Hogar canónico:"
              hcd120_fusion_test.go:90: falta "/hcd-fusion"
      FAIL
      FAIL	mem/tests/contract	0.331s
      FAIL
- 2026-12-20 06:09 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/constitucion' -count=1` (salida 0)
      ok  	mem/tests/contract	0.341s
- 2026-12-20 06:09 -05:00 · tarea 2 · verde · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/playbook' -count=1` (salida 0)
      ok  	mem/tests/contract	0.348s
- 2026-12-20 06:10 -05:00 · tarea 3 · falló · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/skill' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/skill (0.00s)
              hcd120_fusion_test.go:54: falta "rechazo justificado"
      FAIL
      FAIL	mem/tests/contract	0.340s
      FAIL
- 2026-12-20 06:10 -05:00 · tarea 3 · verde · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/skill' -count=1` (salida 0)
      ok  	mem/tests/contract	0.334s
- 2026-12-20 06:10 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/setup/ -run 'HCDSkill|HCDFusion' -count=1` (salida 1)
      --- FAIL: TestHCDFusionInstalledInAllAgents (0.01s)
          hcd_skills_setup_test.go:42: hcd-fusion no está registrada en HCDSkillNames
      FAIL
      FAIL	mem/adapters/primary/setup	0.483s
      FAIL
- 2026-12-20 06:11 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup/ -run 'HCDSkill|HCDFusion' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.913s
- 2026-12-20 06:11 -05:00 · tarea 5 · verde · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/ceremonia' -count=1` (salida 0)
      ok  	mem/tests/contract	0.362s
- 2026-12-20 06:11 -05:00 · tarea 6 · verde · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/cierre' -count=1` (salida 0)
      ok  	mem/tests/contract	0.363s
- 2026-12-20 06:11 -05:00 · tarea 7 · verde · caducada · `go test ./tests/contract/ -run 'TestHCDFusion/define' -count=1` (salida 0)
      ok  	mem/tests/contract	0.326s
- 2026-12-20 06:11 -05:00 · tarea 8 · rojo observado · caducada · `go test ./domain/ -run 'TestPinnedDocs' -count=1` (salida 1)
      --- FAIL: TestPinnedDocs_HuellaActualCoincideConLaPlantilla (0.00s)
          seed_test.go:168: constitution: la plantilla speckit-constitution-gen.md cambió (huella b1ba8bb4d6a2a845d7cd54174e232c63b1acc134bc4b414a8e7061542eecfd06) y el catálogo dice e4a52d5ce2e06a32391815f59e6ac0607b0eb38c24b93502d2e88c6ddeb3c839. Mueve la huella anterior a PreviousDefaultSHA256 y registra la nueva en DefaultSHA256
          seed_test.go:168: playbook: la plantilla hcd/hcd-playbook.md cambió (huella 8bda95f63d4cb759d2fbd1571186c65dfe462ca479d1908c375bc98ab349b352) y el catálogo dice fd576035ef3f94b8c8f075998a06d9cf385b0d5433d2251f58d8fc8dc6a17cbe. Mueve la huella anterior a PreviousDefaultSHA256 y registra la nueva en DefaultSHA256
      FAIL
      FAIL	mem/domain	0.194s
      FAIL
- 2026-12-20 06:11 -05:00 · tarea 8 · verde · vigente · `go test ./domain/ -run 'TestPinnedDocs' -count=1` (salida 0)
      ok  	mem/domain	0.264s
- 2026-12-20 06:12 -05:00 · tarea 9 · verde · vigente · `go test ./tests/contract/... ./adapters/primary/setup/... ./domain/... -count=1` (salida 0)
      ok  	mem/tests/contract	142.005s
      ok  	mem/adapters/primary/setup	9.027s
      ok  	mem/domain	0.376s
      ok  	mem/domain/i18n	0.200s
- 2026-12-20 06:14 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract/ -run 'TestHCDFusion/constitucion' -count=1` (salida 0)
      ok  	mem/tests/contract	0.321s
- 2026-12-20 06:14 -05:00 · tarea 2 · verde · vigente · `go test ./tests/contract/ -run 'TestHCDFusion/playbook' -count=1` (salida 0)
      ok  	mem/tests/contract	0.380s
- 2026-12-20 06:14 -05:00 · tarea 3 · verde · vigente · `go test ./tests/contract/ -run 'TestHCDFusion/skill' -count=1` (salida 0)
      ok  	mem/tests/contract	0.326s
- 2026-12-20 06:14 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/setup/ -run 'HCDSkill|HCDFusion' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	1.014s
- 2026-12-20 06:14 -05:00 · tarea 5 · verde · vigente · `go test ./tests/contract/ -run 'TestHCDFusion/ceremonia' -count=1` (salida 0)
      ok  	mem/tests/contract	0.339s
- 2026-12-20 06:14 -05:00 · tarea 6 · verde · vigente · `go test ./tests/contract/ -run 'TestHCDFusion/cierre' -count=1` (salida 0)
      ok  	mem/tests/contract	0.322s
- 2026-12-20 06:15 -05:00 · tarea 7 · verde · vigente · `go test ./tests/contract/ -run 'TestHCDFusion/define' -count=1` (salida 0)
      ok  	mem/tests/contract	0.374s

## Fusión
work_revision: 738924d4b86f
Huella: constitution_revision 521cfe46f409 · playbook_revision fd576035ef3f
Resultado: sin hallazgos aceptados; impacto con cobertura complete, 0 ciclos (codegraph), ningún archivo tocado cerca de 1000 líneas (el mayor, hcd_skills_setup_test.go, 206).
- Código de producción: solo `HCDSkillNames` (un nombre más, fuente única que ya consumen instalación y desinstalación) y las huellas de `domain/seed.go`; sin ramas especiales, envoltorios, casts ni lógica fuera de su capa. Hogar canónico respetado.
- Pruebas de setup: la lectura de plantillas duplicada en dos pruebas se unificó en `hcdTemplates`, derivada de `HCDSkillNames` (simplificación, no redistribución).
- Listas fijas en `tests/contract` (hcd107, lifecycle_install): rechazo justificado de unificarlas con `HCDSkillNames`; fijan el catálogo público desde fuera y detectan una skill retirada, que una lista derivada no vería.

## Siguiente
Cerrada con aprobación sobre la revisión 738924d4b86f.
