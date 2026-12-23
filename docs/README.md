# Documentación de gomemory

gomemory mantiene memoria persistente para agentes de desarrollo (Claude Code, OpenCode, Codex, Antigravity CLI y Pi). Cada proyecto guarda sus datos en una base SQLite local fuera del árbol de Git y se comunica con el modelo por MCP (Model Context Protocol).

Esta documentación describe gomemory v2.79.0 (2026-12-22). El [CHANGELOG](../CHANGELOG.md) tiene el detalle de cada versión, y cada guía HTML termina con una sección «Historial de versiones» que lista las versiones que cubre su edición.

## Novedades recientes

En v2.79.0, Windows nativo deja de estar soportado: el release publica solo Linux y macOS, y el código, el instalador y el CI ya no tienen piezas para Windows. En Windows, instala gomemory dentro de WSL (HCD-134 y HCD-135).

En v2.78.0, `/hcd-fusion` ofrece al terminar una revisión externa del diff: No (por defecto), ADM, ACR o ambas. La pregunta explica las siglas, no lanza nada sin confirmación y el motor no la exige para cerrar (HCD-133).

En v2.77.0, el motor `mem hcd` exige el paso `/hcd-fusion` antes del cierre: `next_action` lo pide cuando todas las tareas tienen verde, y `analyze` y `close` bloquean si falta la sección `## Fusión` vigente (HCD-131, con «omitida» reconocida tras cualquier separador en HCD-132). `mem doctor` declara en agy el canal hacia el agente en el turno siguiente (HCD-129), y `turn-end` ya deja el aviso de compactación aunque el proceso del agente no esté enlazado con la conversación (HCD-130).

En v2.76.2, `mem doctor` distingue los hooks de Codex instalados de los autorizados. Si Codex no responde, indica «sin verificar». `mem setup-mcp` respeta `CODEX_HOME` al registrar el servidor y migrar los hooks.

En v2.76.1, HCD-123 aclara cómo documentar la validación de dependencias. Si Context7 no responde, HCD-DEPS-01 permite registrar el motivo de la indisponibilidad en lugar del identificador. La comprobación en el registro público sigue siendo obligatoria.

En v2.76.0, la constitución 2.4.0 ya no fija fechas en la cabecera, y la Política Context7 de la §0 explica cómo validar una librería sin clave: con Context7 anónimo y con el comando público del registro de su ecosistema. La regla HCD-DEPS-01 del Playbook la aplica en `/hcd-define` y `/hcd-fusion` (HCD-121, HCD-122). Consulta el [CHANGELOG](../CHANGELOG.md).

En v2.75.0, HCD añade el paso `/hcd-fusion`, una revisión de mantenibilidad del diff antes de `verify --stale`, y la constitución 2.3.0 incorpora la §16.1 «Diseño mantenible» con las reglas HCD-QUALITY del Playbook (HCD-120). Consulta el [MANUAL](MANUAL.md#cómo-se-usa).

En v2.74.5, `mem hcd verify -- <args>` conserva cada argumento y ya no puede registrar un verde falso cuando el comando se escribe en varios argumentos (HCD-119), y `mem doctor` da por comprobada la serie 1.6 de agy (HCD-118). Consulta el [CHANGELOG](../CHANGELOG.md).

En v2.74.4, se completó la refactorización estructural interna (HCD-113 a HCD-117) y se corrigieron cinco hallazgos de auditoría defensiva en la TUI, los hooks por turno y el contenedor. Consulta el [CHANGELOG](../CHANGELOG.md).

En v2.74.3, `mem update` actualiza también las skills de alcance global donde ya hay una copia íntegra de gomemory, sin crear copias nuevas. Consulta el [MANUAL](MANUAL.md).

En v2.74.2, `gitlab-release` opera GitLab por SSH con llave y un token efímero de la API, sin `glab`; tras el tag crea el objeto Release si el workflow no lo hace.

En v2.74.1, `gitlab-release` consulta la [política de documentación](release_gomemory_notes.md#mantener-las-guías-html-vigentes) antes del primer push. El CI valida las guías al integrar y antes de publicar.

En v2.74.0, la skill HCD revisa la rama antes de iniciar o retomar un cambio. Consulta la [política Git](MANUAL.md#política-git-de-hcd-hcd_git_flow-hcd-107).

En v2.73.2, [HCD](HCD-VERIFICATION.md) usa la última respuesta del motor mientras siga vigente. La [guía de publicación](release_gomemory_notes.md) explica cuándo puedes aprovechar esas pruebas antes de enviar el PR y qué debe comprobar GitHub.

En v2.73.1, las consultas de `codegraphcli` (`analyze`, `impact`, `search_code` y `get_symbol`) pasan a solo lectura estricta sin ejecutar `sync` ni `MaybeRefresh` dentro del plazo de 3 s, y `Workspace.Run` acota la salida de `mem hcd verify` a 8 MiB y, si la supera, cancela la comprobación y falla. Son las correcciones de la [auditoría ACR+ADM de v2.73.0](audits/2026-12-14-acr-adm-project.md) (HCD-109, [changelog](../CHANGELOG.md)).

En v2.73.0, HCD desacopla Git por defecto (`hcd_git_flow=off`), permite importar planes aprobados con `mem hcd start --from-plan`, acota Splash a una ronda completa más `--recheck`, y añade `mem hcd impact` junto con `data.impact` en `analyze` ([ARQUITECTURA.md](ARQUITECTURA.md)). Consulta la [guía de instalación](../INSTALLATION.md#8-actualizar) y el [procedimiento para verificar el binario publicado](release_gomemory_notes.md#5-verificar-el-release).

En v2.71.3, las pruebas Go de Linux, el detector de carreras y la cobertura corren en paralelo. El check obligatorio de Linux solo aprueba si pasan los tres trabajos. La [skill `gitlab-release`](../skills/gitlab-release/SKILL.md) extiende la regla a otros repositorios; el [procedimiento de publicación](release_gomemory_notes.md) explica cómo se aplica en gomemory.

En v2.71.2, la skill [`gitlab-release`](../skills/gitlab-release/SKILL.md) consulta los requisitos de CI antes del primer push e integra sin publicar por defecto. Si se solicita una publicación, verifica los archivos servidos sin recompilar el lote del SHA final ([changelog](../CHANGELOG.md)).

En v2.71.1, Antigravity CLI reconoce `/plan` y `/grill-me` solo al inicio del prompt, y el aviso para guardar decisiones ya no se repite cuando un turno tiene varias `ask_question`. `mem doctor` marca como desactualizados los hooks de agy que no cubren el contrato del instalador, y las instrucciones MCP llegan en el idioma del proyecto. Son las correcciones de la [auditoría ACR+ADM de v2.71.0](audits/2026-12-11-acr-adm-project.md) ([changelog](../CHANGELOG.md)).

En v2.71.0, el protocolo y el método de plan piden comprobar la unidad HCD (`mem hcd show --json`) antes de cambiar código y al aprobarse un plan; sin unidad activa, el agente propone una y espera confirmación. En Antigravity CLI, `/plan` entrega el método de plan, aprobar el artefacto del plan trae esa comprobación, el recordatorio de guardado llega también en los turnos autónomos y tras `ask_question`, y `mem doctor` acepta la serie 1.5 ([integración de agy](AGENT-INTEGRATION.md#antigravity-cli-agy), [evidencia](evidence/hcd100/agy-1.5.28.md), [changelog](../CHANGELOG.md)).

En v2.70.1, la identificación de copias locales de `mem` lee `debug/buildinfo` para reconocer binarios de release sin lanzar un subproceso en Windows, y el CI de `test.yml` corre solo en PRs y pushes a `main` sin duplicar ejecuciones en ramas de trabajo. La skill [`gitlab-release`](../skills/gitlab-release/SKILL.md) y el [procedimiento de publicación](release_gomemory_notes.md) documentan también la entrega local sin Git ([changelog](../CHANGELOG.md)).

Desde v2.70.0, `get_symbol` y `search_code` consultan codegraph: dan llamadores de métodos e interfaces, buscan en todos sus lenguajes y aceptan `include_body`. Sin codegraph responden desde el índice propio y lo indican ([changelog](../CHANGELOG.md), [evidencia en Codex](evidence/hcd096/resultados.md)).

Desde v2.69.0, `mem skill gitlab-release` imprime la guía embebida sin abrir un almacén. La guía prepara la versión y actualiza la documentación vigente en el mismo PR o MR que el cambio.

Desde v2.68.0, gomemory instala [`gitlab-release`](../skills/gitlab-release/SKILL.md) en la configuración global de los agentes soportados. La skill guía la integración por PR o MR y la publicación en GitHub y GitLab. Consulta el [procedimiento de gomemory](release_gomemory_notes.md) para identificar el CI y verificar los binarios.

En v2.67.0, HCD empezó a proponer una rama de trabajo cuando la unidad activa está en una rama protegida. Desde v2.73.0 ese aviso solo aparece con `hcd_git_flow=per-unit` ([manual](MANUAL.md#política-git-de-hcd-hcd_git_flow-hcd-107)). Los cambios de versiones anteriores están en el [changelog](../CHANGELOG.md).

## Índice de documentos

| Archivo | Contenido |
|---|---|
| [MANUAL.md](MANUAL.md) | Manual de usuario: comandos, opciones de terminal, configuración de agentes y ejemplos de uso. |
| [ARQUITECTURA.md](ARQUITECTURA.md) | Piezas de código de cada cambio, por versión y unidad HCD (de v2.79.0 hacia atrás). |
| [architecture.md](architecture.md) | Especificación técnica interna: componentes, comandos, tools MCP, hooks, modelo de datos y estructura del repositorio. |
| [CONFIGURATION.md](CONFIGURATION.md) | Variables de entorno (`GOMEMORY_*`) y claves de `.memory/settings.json`, incluida `hcd_git_flow`. |
| [HCD-VERIFICATION.md](HCD-VERIFICATION.md) | Qué comprueba `mem hcd verify`, cómo se calcula la huella y qué límites tiene. |
| [PERFORMANCE.md](PERFORMANCE.md) | Mediciones de duplicados y construcción del contexto, con sus límites. |
| [UNIVERSAL-AGENT-INSTRUCTIONS.md](UNIVERSAL-AGENT-INSTRUCTIONS.md) | Baseline de instrucciones para agentes que gomemory entrega como documento fijado. |
| [USAGE-REPORT-CONTRACT.md](USAGE-REPORT-CONTRACT.md) | Contrato del informe `mem usage --json`. |
| [DATABASE.md](DATABASE.md) | Estructura de tablas e índices en SQLite (migraciones del esquema 1 al 16). |
| [AGENT-INTEGRATION.md](AGENT-INTEGRATION.md) | Guía de integración para arneses y agentes nuevos (niveles 1, 2 y 3). |
| [MEMORY-PROTOCOL.md](MEMORY-PROTOCOL.md) | Formato de mensajes MCP, bloques de contexto y guardado de decisiones o aprendizajes. |
| [socratica.md](socratica.md) | Herramienta de clarificación socrática para refinar tareas antes de codificar. |
| [expand.md](expand.md) | Reglas operativas en pre-tool: bloquean editar código y archivos de texto del proyecto con scripts, y redirigen la búsqueda de código al grafo. |
| [lessons.md](lessons.md) | Registro de incidentes técnicos y decisiones tomadas ante problemas de concurrencia o límites de entorno. |
| [CONSOLE-THEMES.md](CONSOLE-THEMES.md) | Configuración de color y temas visuales para la interfaz de consola. |
| [CLI-VISUAL-TDD.md](CLI-VISUAL-TDD.md) | Pruebas de contrato visual para interfaces de terminal. |
| [release_gomemory_notes.md](release_gomemory_notes.md) | Procedimiento de publicación y empaquetado multiplataforma con GoReleaser. |
| [adr/](adr/) | Decisiones de arquitectura registradas (migración al abrir la base, estado de control HCD en SQLite, retirada de HCD v1). |
| [audits/](audits/) | Informes de auditorías ACR y ADM con seguimiento de cierres verificados. |
| [evidence/](evidence/) | Evidencia de unidades HCD: `hcd015`, `hcd076` y `hcd077` (Codex 0.167.0), `hcd088`, `hcd095`, `hcd096` (CodeGraph en Codex) y `hcd100` (agy 1.5.28). |

## Guías de referencia

Documentos en formato HTML preparados para lectura en pantalla o impresión directa a PDF:

Las cinco guías corresponden a [gomemory v2.79.0](https://github.com/Sayoner-000/gomemory/releases/tag/v2.79.0). Para consultar una edición anterior, abre `docs/` en el [tag correspondiente](https://github.com/Sayoner-000/gomemory/tags).

- [Guía rápida HCD (Guia-Rapida-HCD_GOMEMORY-v2.79.html)](Guia-Rapida-HCD_GOMEMORY-v2.79.html): resumen del flujo de trabajo con unidades HCD, diferencias entre la vía rápida y la ceremonia completa, y comandos de verificación.
- [Guía SDD y HCD (Guia-SDD_HCD_GOMEMORY-v2.79.html)](Guia-SDD_HCD_GOMEMORY-v2.79.html): coordinación entre especificaciones formales con Spec Kit y el ciclo de comprobación de HCD.
- [Guía técnica (Guia-Tecnica_GOMEMORY-v2.79.html)](Guia-Tecnica_GOMEMORY-v2.79.html): arquitectura del proyecto en 14 capítulos, de la visión general a la calidad y la verificación.
- [Guía de explicación para desarrolladores (Guia-Explicacion-Developers-GOMEMORY.html)](Guia-Explicacion-Developers-GOMEMORY.html): introducción visual para equipos de ingeniería: cómo funciona gomemory, su arquitectura y cómo adoptarlo.
- [Manual de referencia para desarrolladores (Manual-Referencia-Developers-GOMEMORY.html)](Manual-Referencia-Developers-GOMEMORY.html): referencia detallada de protocolos, flujos de hooks/MCP, glosario y anexo sobre los grafos de código (`gomemory` y `CodeGraph`) y el guardarraíl `graph-before-grep`.

## Idioma del proyecto (`es` / `en`)

Desde la v2.52.0 (HCD-056), gomemory incluye plantillas y avisos en español (`es`, por defecto) e inglés (`en`), empaquetados en `infrastructure/templates/locales/<código>/`.

Durante la instalación, `mem install` pregunta qué idioma usar o recibe `--lang es|en` en modo no interactivo. Para cambiarlo más adelante basta con ejecutar `mem lang en` o `mem lang es` (o `mem lang` sin argumentos para elegirlo en una lista). El ajuste se guarda en `.memory/settings.json` (`language`) y surte efecto en la siguiente llamada a `get_context`, `get_plan_context`, `mem://context`, `mem context` y los hooks de ciclo de vida, sin reiniciar el servidor MCP ni la sesión del agente.

## Herramientas nativas y reglas de trabajo

En cualquier proyecto con gomemory, el hook de pre-tool bloquea leer, buscar o editar código por consola y pide usar las herramientas del harness o el grafo de código. Cubre también las rutas de otros repositorios. En Codex, que no tiene lectura nativa, solo avisa. La referencia de las cuatro reglas de serie está en [expand.md](expand.md#reglas-de-herramientas-nativas).

Las reglas de trabajo que gomemory siembra por defecto van por la v4 (desde la v2.60.0): cuatro bloques (evidencia, proceso, herramientas y memoria), consultar el grafo antes de editar y de buscar, y un glosario con las siglas ACR, ADM y HCD. Los proyectos con reglas anteriores sin editar se actualizan solos con `mem update`. Ver [MANUAL.md](MANUAL.md), sección 7bis.

## Subagente splash: revisor sin contexto

El subagente `splash` existe para evitar el sesgo de confirmación al revisar código o especificaciones.

Cuando un agente trabaja durante varios turnos en un proyecto, acumula contexto de las decisiones y discusiones previas (el modelo del elefante). Si ese mismo agente revisa una definición técnica, tiende a dar por sentadas premisas que nunca se escribieron en el documento o pasa por alto rutas que no existen porque recuerda la intención original.

gomemory implementa para este caso el modelo de revisor de contexto cero (el modelo del pez dorado o goldfish, denominado `splash`):
- Inicia la sesión sin memorias históricas del proyecto ni bloques de contexto previo.
- No dispone de herramientas MCP para escribir o buscar recuerdos.
- Solo utiliza herramientas de lectura del sistema de archivos (`read`, `grep`, `glob`) para contrastar el documento con el estado real del repositorio.

### Soporte por agente

El comando `mem setup` configura la plantilla de `splash` en los entornos presentes en la máquina:

| Entorno | Archivo instalado | Invocación | Aislamiento en gomemory |
|---|---|---|---|
| Claude Code | `~/.claude/agents/splash.md` | Subagente `splash` (`/splash`) | `SubagentStart` detecta `agent_type: "splash"` y no inyecta recuerdos. La plantilla usa `omitClaudeMd: true` y solo permite lectura de archivos. |
| OpenCode | `~/.config/opencode/agents/splash.md` | Subagente `splash` mediante la herramienta `task` | El plugin de OpenCode intercepta la sesión hija y no envía el aviso de subagente ni el bloque de protocolo. |
| Antigravity (agy) | `~/.gemini/config/agents/splash/agent.md` | `invoke_subagent` con `TypeName: "splash"` | El hook `classifyAgySubagent` identifica el nombre en pre-tool; `SessionStart` suprime el contexto y la configuración fija `inheritMcp: false`. |
| Codex | `~/.codex/agents/splash.toml` | `spawn_agent(agent_type: "splash", fork_turns: "none")` | La plantilla opera en `sandbox_mode = "read-only"`. Las instrucciones prohíben llamar herramientas MCP. Si el padre no pasa `fork_turns: "none"`, el hook pre-tool emite un aviso. |

### Revisión en la ceremonia de aprobación

En la ceremonia completa de HCD, el paso `/hcd-approve` propone ejecutar `splash` sobre el archivo de la unidad antes de pedir la aprobación formal.

La revisión busca rutas que no existen en el disco, criterios de aceptación que no se pueden medir, afirmaciones sin respaldo técnico y contradicciones entre apartados del documento.

Los problemas detectados se clasifican en dos niveles:
1. Hallazgos bloqueantes (Blocker): impiden pedir la aprobación hasta que la persona decida corregir el documento o descartar el aviso de forma explícita.
2. Hallazgos informativos (Major y Nit): sugerencias de redacción o advertencias menores que no detienen el flujo.

Cada unidad admite una sola ronda completa de Splash; las revisiones siguientes con `--recheck` solo comprueban los hallazgos que quedaron abiertos (desde v2.73.0, HCD-107). Corregir la definición antes de aprobarla evita reescribirla después de implementar, lo que invalidaría las comprobaciones de todas las tareas.

## Comandos frecuentes

```bash
# Diagnóstico de integración y estado de agentes
mem doctor

# Retirar del almacén global los stores vacíos sin uso en 7 días
mem gc --empty-stores

# Estado de la unidad de trabajo activa
mem hcd
mem hcd status
mem hcd analyze

# Pruebas afectadas, impacto de un símbolo y ciclos de importación (solo lectura)
mem hcd impact

# Historial de decisiones asociadas a un archivo y renombre de unidades
mem hcd history [texto] [--file ruta/al/archivo]
mem hcd rename [HCD-NNN] --title "Nuevo título"

# Gestión de documentos fijados del proyecto
mem docs list
mem docs show rules
mem docs show constitution

# Cambio de idioma del proyecto en caliente (es / en)
mem lang
mem lang en
mem lang es

# Configuración y actualización de plantillas de agente
mem setup
mem update
```
