# Cerrar hallazgos H-01 a H-04 de la auditoría ACR+ADM v2.71.0

ID: HCD-101
Tipo: fix
Carril: fast
Motivo: fix con cuatro defectos reproducidos en código y corrección mínima propuesta; sin decisiones interdependientes

## Intención
Que /plan en agy solo se detecte como comando, el aviso de decisiones no se acumule, el bloque de instrucciones MCP respete el idioma configurado y mem doctor detecte hooks de agy desactualizados

## Reproducción
Origen: `docs/audits/2026-12-11-acr-adm-project.md` (H-01 a H-04, verificados de nuevo en código sobre 6b70d9d; memoria 2573).

- **H-01**: `agyPlanCommand` (`adapters/primary/cli/hook_agy.go:304`) coincide con `/plan.md`, `/plan.txt`, `lee /grill-me.txt` y `no uses /plan aquí`. En el primer `PreInvocation` de agy, `planAgyHookFor` añade `permission_mode=plan`. Después, `planEntryFromPromptFor` (`adapters/primary/cli/cmd_hook.go`) entrega el documento completo, reclama el marcador de una vez por sesión y registra una entrada `plan_entry` falsa en la telemetría de HCD-100. Cuando la persona usa `/plan` de verdad, solo recibe el recordatorio corto.
- **H-02**: con dos `ask_question` seguidos en un turno, cada `PreToolUse` ejecuta `nudge --only=decision`, que no tiene pausa entre avisos, y `agyPendingStore.push` añade otra copia con `O_APPEND`. El siguiente `PreInvocation` inyecta dos veces «DECISIONES».
- **H-03**: `buildIntegrationBlock()` (`adapters/primary/cli/cmd_install.go:640`) no recibe idioma y `newMCPServer` (`adapters/primary/cli/cmd_mcp.go:116`) la usa como `Instructions`. Con `language=en`, el cliente MCP recibe todo el bloque del protocolo en español, incluido el párrafo «Unidades HCD» de HCD-100, aunque la traducción EN existe en `infrastructure/templates/locales/en/get_context.md.tmpl`.
- **H-04**: un hooks.json de agy (en ~/.gemini/config) con el matcher de `PreToolUse` anterior a v2.71.0, sin `ask_question`, aparece como `OK` en `mem doctor`. La causa es que `InspectAgyEntry` (`adapters/primary/setup/agy_setup.go:227`) solo busca la subcadena `hook agy PreInvocation`. En cambio, `agyExpandWired` (`adapters/primary/setup/expand_wiring.go:45`) sí lo marca como no cableado.

Cada hallazgo se reproduce con un test nuevo que falla con el código actual (rojo antes del cambio).

## Alcance
Incluido: (H-01) `/plan` y `/grill-me` solo cuentan como comando al inicio del prompt, seguidos de fin o de un espacio en blanco. Se apoya en la evidencia de HCD-099 (memoria 2549): en el transcript real de agy 1.5.28, `lastUserInput` empieza por `/plan`. Tests en `adapters/primary/cli/hcd101_test.go` (y el caso revertido en `adapters/primary/cli/hcd099_agy_test.go`), con casos positivos y negativos y el marcador intacto en los negativos. (H-02) `agyPendingStore.push` no añade un texto que ya esté en la cola de la conversación; test con dos `ask_question` y un solo «DECISIONES». (H-03) `buildIntegrationBlock` recibe el idioma y traduce el bloque completo de instrucciones MCP a ES y EN mediante el catálogo de locales, sin literales en el código; `newMCPServer` le pasa el idioma configurado; test con `language=en` y con `language=es`. (H-04) `InspectAgyEntry` marca `outdated` con su remedio cuando los hooks de gomemory no cubren todos los eventos y matchers que exige el instalador, y reutiliza la comprobación de `agyExpandWired`; test con fixture v2.70.x (`outdated`) y fixture actual (`OK`).

Excluido: cambiar el patrón del paquete externo agy-gomemory; una pausa temporal entre avisos de decisión (basta con no duplicarlos en la cola); traducir otros textos del instalador o de la CLI fuera del bloque de instrucciones MCP; reparar el hooks.json de agy automáticamente desde `mem doctor` (solo diagnostica y propone el remedio); las herramientas que faltaban en la auditoría (govulncheck, staticcheck, gitleaks, semgrep, shellcheck).

## ¿Qué pasa si no lo hacemos?
- H-01: mencionar una ruta o el comando gasta la entrega del método de plan de la sesión. El plan real llega sin método y la telemetría `plan_entry` cuenta entradas que no ocurrieron.
- H-02: en turnos con varias preguntas, el contexto de agy se llena de avisos repetidos.
- H-03: los clientes en inglés reciben el protocolo obligatorio en español, contra el contrato bilingüe (memorias 2110 y 2112).
- H-04: quien actualiza el binario sin reinstalar los hooks de agy no recibe nunca el aviso de decisiones, y `mem doctor` le dice que todo está bien.

## Alternativa más barata
- H-01: anclar el patrón al inicio del prompt es el cambio de una línea que propone el informe. No hay nada más barato que conserve la detección real.
- H-02: quitar duplicados al vaciar la cola es igual de barato, pero la cola seguiría creciendo en disco. Por eso se elige quitarlos al añadir.
- H-03: traducir solo el párrafo HCD con `ResolveHint` es más barato, pero deja el bloque mezclado en dos idiomas. Se descarta porque no cumple la intención.
- H-04: comprobar solo la subcadena `ask_question` es más barato, pero volvería a quedarse atrás con el siguiente cambio de matcher. Reutilizar `agyExpandWired` cuesta lo mismo y sigue al contrato del instalador.


## Aclaraciones
- [x] Q1. ¿Dónde debe reconocerse /plan (y /grill-me) en agy? HCD-099 decidió «como palabra en cualquier posición» (test: «revisa /plan, por favor» entra en plan), pero eso hace que /plan.md o «no uses /plan aquí» consuman la entrega única. → Solo al inicio del prompt: ^\s*/(plan|grill-me) seguido de fin o espacio. Revierte el caso «revisa /plan, por favor» de HCD-099 (apartado A, tarea 2): el transcript real de agy 1.5.28 muestra lastUserInput empezando por /plan, y la detección en cualquier posición consumía la entrega única con rutas y menciones.

## Checklist
- [x] 1. La reproducción ya no falla: los cuatro tests de reproducción de H-01 a H-04 pasan → go test ./adapters/primary/cli ./adapters/primary/setup -run 'TestHCD101' -count=1
- [x] 2. H-01: `/plan` y `/grill-me` solo al inicio del prompt; `/plan.md`, `no uses /plan aquí` y `lee /grill-me.txt` no entran en plan ni consumen el marcador → go test ./adapters/primary/cli -run 'TestHCD101PlanOnlyAtPromptStart|TestHCD099Plan' -count=1
- [x] 3. H-02: dos `ask_question` seguidos dejan un solo aviso de decisiones en el siguiente PreInvocation → go test ./adapters/primary/cli -run 'TestHCD101DecisionNudgeNotDuplicated|TestHCD099DecisionNudge' -count=1
- [x] 4. H-03: las instrucciones MCP salen completas en el idioma configurado (es y en) → go test ./adapters/primary/cli -run 'TestHCD101MCPInstructionsLocalized' -count=1
- [x] 5. H-04: `InspectAgyEntry` da `outdated` con remedio ante un hooks.json de agy sin `ask_question` y `OK` con el actual → go test ./adapters/primary/setup -run 'TestHCD101DoctorAgyOutdatedMatcher' -count=1
- [x] 6. Regresión: vet y suite completa en verde (no tiene rojo: no reproduce ningún defecto, solo protege lo demás) → go vet ./... && go test ./... -count=1

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-11 20:45 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli ./adapters/primary/setup -run 'TestHCD101' -count=1` (salida 1)
      --- FAIL: TestHCD101DecisionNudgeNotDuplicated (0.00s)
          hcd101_test.go:53: el aviso de decisiones llega 3 veces, quiero 1: {"injectSteps":[{"ephemeralMessage":"OTRO-CONTEXTO\n\nAVISO-DECISIONES\n\nAVISO-DECISIONES\n\nAVISO-DECISIONES"}]}
      --- FAIL: TestHCD101MCPInstructionsLocalized (0.06s)
          hcd101_test.go:99: en: las instrucciones contienen el texto español "### Unidades HCD"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "Antes de cambiar código"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "GUARDAR PROACTIVAMENTE"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "Prioridad de recuperación"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "Este proyecto tiene el servidor MCP"
          hcd101_test.go:104: en: falta "### HCD units"
          hcd101_test.go:104: en: falta "Before changing code"
          hcd101_test.go:104: en: falta "SAVE PROACTIVELY"
          hcd101_test.go:104: en: falta "Retrieval priority"
          hcd101_test.go:104: en: falta "This project has the"
      FAIL
      FAIL	mem/adapters/primary/cli	0.447s
      --- FAIL: TestHCD101DoctorAgyOutdatedMatcher (0.00s)
          hcd101_agy_doctor_test.go:35: matcher v2.70.x: quiero outdated con remedio, hay ok (hooks de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD101DoctorAgyOutdatedMatcher397188549/001/.gemini/config/hooks.json; sin compresión automática de salidas ni aviso tras compactar)
      FAIL
      FAIL	mem/adapters/primary/setup	0.296s
      FAIL
- 2026-12-11 20:45 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD101MCPInstructionsLocalized' -count=1` (salida 1)
      --- FAIL: TestHCD101MCPInstructionsLocalized (0.05s)
          hcd101_test.go:99: en: las instrucciones contienen el texto español "### Unidades HCD"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "Antes de cambiar código"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "GUARDAR PROACTIVAMENTE"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "Prioridad de recuperación"
          hcd101_test.go:99: en: las instrucciones contienen el texto español "Este proyecto tiene el servidor MCP"
          hcd101_test.go:104: en: falta "### HCD units"
          hcd101_test.go:104: en: falta "Before changing code"
          hcd101_test.go:104: en: falta "SAVE PROACTIVELY"
          hcd101_test.go:104: en: falta "Retrieval priority"
          hcd101_test.go:104: en: falta "This project has the"
      FAIL
      FAIL	mem/adapters/primary/cli	0.270s
      FAIL
- 2026-12-11 20:45 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD101DecisionNudgeNotDuplicated|TestHCD099DecisionNudge' -count=1` (salida 1)
      --- FAIL: TestHCD101DecisionNudgeNotDuplicated (0.00s)
          hcd101_test.go:53: el aviso de decisiones llega 3 veces, quiero 1: {"injectSteps":[{"ephemeralMessage":"OTRO-CONTEXTO\n\nAVISO-DECISIONES\n\nAVISO-DECISIONES\n\nAVISO-DECISIONES"}]}
      FAIL
      FAIL	mem/adapters/primary/cli	0.224s
      FAIL
- 2026-12-11 20:45 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/cli -run 'TestHCD101PlanOnlyAtPromptStart|TestHCD099Plan' -count=1` (salida 1)
      --- FAIL: TestHCD101PlanOnlyAtPromptStart (0.00s)
          hcd101_test.go:28: "/plan.md": no es el comando /plan y trae permission_mode=plan
          hcd101_test.go:28: "/plan.txt": no es el comando /plan y trae permission_mode=plan
          hcd101_test.go:28: "no uses /plan aquí": no es el comando /plan y trae permission_mode=plan
          hcd101_test.go:28: "lee /grill-me.txt": no es el comando /plan y trae permission_mode=plan
          hcd101_test.go:28: "revisa /plan, por favor": no es el comando /plan y trae permission_mode=plan
          hcd101_test.go:28: "/plan:": no es el comando /plan y trae permission_mode=plan
          hcd101_test.go:28: "/plan.": no es el comando /plan y trae permission_mode=plan
      FAIL
      FAIL	mem/adapters/primary/cli	0.224s
      FAIL
- 2026-12-11 20:45 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/setup -run 'TestHCD101DoctorAgyOutdatedMatcher' -count=1` (salida 1)
      --- FAIL: TestHCD101DoctorAgyOutdatedMatcher (0.00s)
          hcd101_agy_doctor_test.go:35: matcher v2.70.x: quiero outdated con remedio, hay ok (hooks de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD101DoctorAgyOutdatedMatcher1455675849/001/.gemini/config/hooks.json; sin compresión automática de salidas ni aviso tras compactar)
      FAIL
      FAIL	mem/adapters/primary/setup	0.148s
      FAIL
- 2026-12-11 20:46 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD101PlanOnlyAtPromptStart|TestHCD099Plan' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.296s
- 2026-12-11 20:46 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD101DecisionNudgeNotDuplicated|TestHCD099DecisionNudge' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.298s
- 2026-12-11 20:48 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD101MCPInstructionsLocalized' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.333s
- 2026-12-11 20:49 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli ./adapters/primary/setup -run 'TestHCD101' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.266s
      ok  	mem/adapters/primary/setup	0.125s
- 2026-12-11 20:49 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/setup -run 'TestHCD101DoctorAgyOutdatedMatcher' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.149s
- 2026-12-11 20:49 -05:00 · tarea 6 · verde · caducada · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.668s
      ok  	mem/adapters/secondary/hostbind	0.271s
      ok  	mem/adapters/secondary/i18n	0.141s
      ok  	mem/adapters/secondary/launcher	0.549s
      ok  	mem/adapters/secondary/persistence	28.651s
      ok  	mem/adapters/secondary/release	0.605s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.197s
      ok  	mem/adapters/secondary/speckit	0.132s
      ok  	mem/adapters/secondary/tokens	0.115s
      ok  	mem/adapters/secondary/usage	0.125s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	55.536s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.284s
      ok  	mem/domain/i18n	0.140s
      ok  	mem/infrastructure	2.384s
      ok  	mem/tests/contract	99.606s
      ok  	mem/tests/integration	52.213s
      ?   	mem/version	[no test files]
- 2026-12-11 20:51 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD101PlanOnlyAtPromptStart|TestHCD099Plan' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.258s
- 2026-12-11 20:51 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD101DecisionNudgeNotDuplicated|TestHCD099DecisionNudge' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.258s
- 2026-12-11 20:51 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run 'TestHCD101MCPInstructionsLocalized' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.299s
- 2026-12-11 20:54 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli ./adapters/primary/setup -run 'TestHCD101' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.461s
      ok  	mem/adapters/primary/setup	0.321s
- 2026-12-11 20:54 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD101PlanOnlyAtPromptStart|TestHCD099Plan' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.254s
- 2026-12-11 20:54 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD101DecisionNudgeNotDuplicated|TestHCD099DecisionNudge' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.258s
- 2026-12-11 20:54 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD101MCPInstructionsLocalized' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.310s
- 2026-12-11 20:54 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/setup -run 'TestHCD101DoctorAgyOutdatedMatcher' -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.148s
- 2026-12-11 20:54 -05:00 · tarea 6 · verde · vigente · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.394s
      ok  	mem/adapters/secondary/hostbind	0.272s
      ok  	mem/adapters/secondary/i18n	0.128s
      ok  	mem/adapters/secondary/launcher	0.502s
      ok  	mem/adapters/secondary/persistence	30.872s
      ok  	mem/adapters/secondary/release	0.563s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.162s
      ok  	mem/adapters/secondary/speckit	0.122s
      ok  	mem/adapters/secondary/tokens	0.113s
      ok  	mem/adapters/secondary/usage	0.111s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	56.882s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.270s
      ok  	mem/domain/i18n	0.144s
      ok  	mem/infrastructure	1.573s
      ok  	mem/tests/contract	98.510s
      ok  	mem/tests/integration	54.259s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión c61370301bd7.
