# Documentación de gomemory

En v2.66.5 `mem doctor --fix` deja de proponer una acción que no puede arreglar un agy en una versión sin comprobar: ese caso sale como «sin corrección automática», y la compatibilidad de agy se decide con una lista de series comprobadas, cada una con su evidencia ([manual](MANUAL.md#mem-doctor---fix--reparar-y-volver-a-diagnosticar), [evidencia](evidence/hcd088/agy-1.5.25.md)). En v2.66.4 `mem doctor` detecta las memorias que quedaron fuera del índice de búsqueda o con un texto antiguo, y `mem optimize` o `mem doctor --fix` las vuelven a indexar ([manual](MANUAL.md#optimizar-grafos-relaciones-e-índices-mem-optimize)). En v2.66.3 `mem doctor` comprueba si el almacén de originales admite escritura sin borrar ni expulsar ningún original ([manual](MANUAL.md)). En v2.66.2 `mem gc --empty-stores` muestra por qué no pudo renombrar un store, para distinguir una base abierta de un problema de permisos ([manual](MANUAL.md#retirar-stores-vacíos-del-almacén-global-mem-gc---empty-stores)). En v2.66.1 los instincts de comandos guardan solo el patrón, sin el comando ni sus rutas, no aprenden lo que las reglas de herramientas nativas advierten o bloquean y solo se promueven entre repositorios Git reales, con los worktrees contados una vez ([expand.md](expand.md#instincts)). En v2.66.0 el historial HCD se pone al día solo cuando lo consultas (`mem hcd history`, `hcd_history`, `get_plan_context`), `mem hcd clarify` rechaza respuestas que solo nombran una opción, `mem gc --empty-stores` retira los stores vacíos del almacén global y cerrar una sesión borra lo que se le había registrado como entregado ([manual](MANUAL.md#retirar-stores-vacíos-del-almacén-global-mem-gc---empty-stores), [auditoría](audits/2026-12-06-acr-adm-project.md)). En v2.65.0 llega la skill `data-intensive-design` para diseñar y revisar sistemas de datos ([README](../skills/data-intensive-design/README.md)), cada skill instalada lleva un `.gomemory-skill.json` con su versión y su hash, `settings.json` ya no pierde ajustes al guardarlo con un binario de otra versión y `mem uninstall --all` retira también las skills HCD ([manual](MANUAL.md)). En v2.64.0 Codex deja de recibir el `ToolSearch` que no puede ejecutar y el recordatorio de modo plan en cada turno: sale al inicio, tras compactar y cuando el prompt pide un plan ([manual](MANUAL.md), [mediciones](evidence/hcd077/after.md)). En v2.63.0 `mem hcd rectify-red` registra los intentos de rojo cuyo comando pasó sin borrar la evidencia original, `codex_context_budget` acota el arranque de Codex y el hook shell admite la versión 0.167.0 para comprimir salidas de Bash ([manual](MANUAL.md), [mediciones](evidence/hcd076/after.md)). En v2.62.2 `mem hcd analyze` vuelve a avisar con `PATH-MISSING` de las rutas y directorios ausentes bajo `tools/`, `server/` o `resources/`, y solo descarta los métodos MCP concretos ([manual](MANUAL.md), [auditoría](audits/2026-12-03-acr-adm-project.md)). En v2.62.1 `mem hcd analyze` deja de dar `PATH-MISSING` con los métodos MCP como `resources/templates/list` y con un nombre de archivo sin directorio cuando el documento cita también su ruta completa ([manual](MANUAL.md)). En v2.62.0 el servidor MCP tiene tests contra la revisión 2026-07-28 del protocolo, marca como `private` todo lo que un cliente puede guardar en caché y deja de anunciar `logging` ([manual](MANUAL.md#4-servidor-mcp-por-stdio)). En v2.61.2 `mem update` y el aviso de versión nueva también toman la última versión de la redirección de releases, y usan `GITHUB_TOKEN` si la API hace falta ([manual](MANUAL.md)). En v2.61.1 `install.sh` toma la última versión de la redirección de releases y ya no falla cuando se agota el límite anónimo de la API de GitHub. También desaparecen los últimos restos de ADR sync en el código ([auditoría](audits/2026-11-28-acr-adm-project.md)). En v2.61.0 se retiran la sincronización de ADR (`mem adr-sync`) y la anotación de impacto con todo lo que leía hotspots, porque CodeGraph no da ni ADR ni fan-in. Un `settings.json` con los ajustes antiguos sigue cargando ([manual](MANUAL.md)). En v2.60.1 `graph-before-grep` reconoce el patrón pegado a la opción (`-e'texto'`) y deja buscar texto literal también así ([expand.md](expand.md#reglas-de-herramientas-nativas)). En v2.60.0 desaparecen los últimos restos del proveedor de grafo anterior: `mem doctor` reconoce CodeGraph por su propio hook, los ajustes heredados se normalizan solos y la salida de `codegraph_explore` llega sin recortes. Las reglas de expand bloquean también la edición por consola de Markdown, plantillas y configuración, y dejan buscar texto literal en código ([expand.md](expand.md#reglas-de-herramientas-nativas)). Las reglas de trabajo por defecto pasan a la v4: el agente consulta el grafo antes de editar y antes de buscar, y busca decisiones previas antes de cambiar algo ([manual](MANUAL.md)). En v2.59.0 llegó `mem doctor --fix` ([manual](MANUAL.md#mem-doctor---fix--reparar-y-volver-a-diagnosticar)) y la huella HCD pasó a depender solo del contenido ([Verificación HCD y sus límites](HCD-VERIFICATION.md)).

Índice y referencias técnicas de gomemory (versión 2.66.5).

Consulta [Rendimiento](PERFORMANCE.md) para los cambios en duplicados y contexto, sus mediciones y sus límites.

gomemory mantiene memoria persistente para agentes de desarrollo (Claude Code, OpenCode, Codex y Antigravity CLI). Cada proyecto almacena sus datos en una base SQLite local fuera del árbol de Git y se comunica con el modelo mediante el protocolo MCP (Model Context Protocol).

## Índice de documentos

| Archivo | Contenido |
|---|---|
| [MANUAL.md](MANUAL.md) | Manual de usuario: comandos, opciones de terminal, configuración de agentes y ejemplos de uso. |
| [ARQUITECTURA.md](ARQUITECTURA.md) | Resumen de diseño: separación por capas, SQLite, resolución de identidad de procesos con hostbind y ciclo de vida. |
| [architecture.md](architecture.md) | Especificación técnica interna: ciclo de eventos de hooks, compresión de contexto y estructura del grafo. |
| [CONFIGURATION.md](CONFIGURATION.md) | Variables de entorno del sistema (`GOMEMORY_*`), límites de almacenamiento y tiempos de espera. |
| [DATABASE.md](DATABASE.md) | Estructura de tablas e índices en SQLite (migraciones del esquema 1 al 16). |
| [AGENT-INTEGRATION.md](AGENT-INTEGRATION.md) | Guía de integración para arneses y agentes nuevos (niveles 1, 2 y 3). |
| [MEMORY-PROTOCOL.md](MEMORY-PROTOCOL.md) | Formato de mensajes MCP, bloques de contexto y guardado de decisiones o aprendizajes. |
| [socratica.md](socratica.md) | Herramienta de clarificación socrática para refinar tareas antes de codificar. |
| [expand.md](expand.md) | Reglas operativas en pre-tool: bloquean editar código y archivos de texto del proyecto con scripts, y redirigen la búsqueda de código al grafo. |
| [lessons.md](lessons.md) | Registro de incidentes técnicos y decisiones tomadas ante problemas de concurrencia o límites de entorno. |
| [CONSOLE-THEMES.md](CONSOLE-THEMES.md) | Configuración de color y temas visuales para la interfaz de consola. |
| [CLI-VISUAL-TDD.md](CLI-VISUAL-TDD.md) | Pruebas de contrato visual para interfaces de terminal. |
| [release_gomemory_notes.md](release_gomemory_notes.md) | Procedimiento de publicación y empaquetado multiplataforma con GoReleaser. |
| [audits/](audits/) | Informes de auditorías ACR y ADM con seguimiento de cierres verificados. |
| [evidence/hcd076/](evidence/hcd076/) | Mediciones de Codex 0.167.0, sonda del hook shell y límites del ajuste de arranque. |
| [evidence/hcd077/](evidence/hcd077/) | Primer prompt y recordatorio de plan en Codex: mediciones antes y después, y sonda de `permission_mode` en 0.167.0. |

## Guías de referencia

Documentos en formato HTML preparados para lectura en pantalla o impresión directa a PDF:

- [Guía rápida HCD (Guia-Rapida-HCD_GOMEMORY-v2.56.html)](Guia-Rapida-HCD_GOMEMORY-v2.56.html): resumen del flujo de trabajo con unidades HCD, diferencias entre la vía rápida y la ceremonia completa, y comandos de verificación.
- [Guía SDD y HCD (Guia-SDD_HCD_GOMEMORY-v2.56.html)](Guia-SDD_HCD_GOMEMORY-v2.56.html): coordinación entre especificaciones formales con Spec Kit y el ciclo de comprobación de HCD.
- [Guía técnica (Guia-Tecnica_GOMEMORY-v2.56.html)](Guia-Tecnica_GOMEMORY-v2.56.html): desglose de arquitectura del proyecto en 14 secciones, desde persistencia hasta compresión de respuestas.
- [Guía de explicación para desarrolladores (Guia-Explicacion-Developers-GOMEMORY.html)](Guia-Explicacion-Developers-GOMEMORY.html): guía visual e introductoria para equipos de ingeniería sobre el funcionamiento, arquitectura y adopción de gomemory.
- [Manual de referencia para desarrolladores (Manual-Referencia-Developers-GOMEMORY.html)](Manual-Referencia-Developers-GOMEMORY.html): referencia detallada de protocolos, flujos de hooks/MCP, glosario y anexo sobre los grafos de código (`gomemory` y `CodeGraph`) y el guardarraíl `graph-before-grep`.

## Idioma del proyecto (`es` / `en`)

Desde la v2.52.0 (HCD-056), gomemory incluye plantillas y avisos en español (`es`, por defecto) e inglés (`en`), empaquetados en `infrastructure/templates/locales/<código>/`.

Durante la instalación, `mem install` pregunta qué idioma usar o recibe `--lang es|en` en modo no interactivo. Para cambiarlo más adelante basta con ejecutar `mem lang en` o `mem lang es` (o `mem lang` sin argumentos para elegirlo en una lista). El ajuste se guarda en `.memory/settings.json` (`language`) y surte efecto en la siguiente llamada a `get_context`, `get_plan_context`, `mem://context`, `mem context` y los hooks de ciclo de vida, sin reiniciar el servidor MCP ni la sesión del agente.

## Herramientas nativas y reglas de trabajo

En cualquier proyecto con gomemory, el hook de pre-tool bloquea leer, buscar o editar código por consola y pide usar las herramientas del harness o el grafo de código. Cubre también las rutas de otros repositorios. En Codex, que no tiene lectura nativa, solo avisa. La referencia de las cuatro reglas de serie está en [expand.md](expand.md#reglas-de-herramientas-nativas).

Las reglas de trabajo que gomemory siembra por defecto van por la v4 (desde la v2.60.0): cuatro bloques (evidencia, proceso, herramientas y memoria), consultar el grafo antes de editar y de buscar, y un glosario con las siglas ACR, ADM y HCD. Los proyectos con reglas anteriores sin editar se actualizan solos con `mem update`. Ver [MANUAL.md](MANUAL.md), sección 7bis.

## Subagente splash: revisor sin contexto

El subagente `splash` resuelve un problema recurrente al revisar código o especificaciones: el sesgo de confirmación.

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

La revisión analiza cuatro puntos: rutas que no existen en el disco, criterios de aceptación que no se pueden medir, afirmaciones sin respaldo técnico y contradicciones entre apartados del documento.

Los problemas detectados se clasifican en dos niveles:
1. Hallazgos bloqueantes (Blocker): impiden pedir la aprobación hasta que la persona decida corregir el documento o descartar el aviso de forma explícita.
2. Hallazgos informativos (Major y Nit): sugerencias de redacción o advertencias menores que no detienen el flujo.

Detectar estos errores antes de la aprobación evita tener que reescribir la definición después de implementar, lo que obligaría a reiniciar las comprobaciones de todas las tareas.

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
