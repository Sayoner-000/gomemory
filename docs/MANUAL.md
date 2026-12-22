# Manual de usuario

Guía para instalar, configurar y usar gomemory con los agentes compatibles. Describe gomemory v2.78.0; los cambios de cada versión están en [CHANGELOG.md](../CHANGELOG.md). Para actualizar, ejecuta `mem update` y reinicia los servidores MCP que sigan activos con la versión anterior.

Los límites de la verificación HCD están en [HCD-VERIFICATION.md](HCD-VERIFICATION.md) y las mediciones de rendimiento, en [PERFORMANCE.md](PERFORMANCE.md).

## Índice

1. [Instalación Rápida](#1-instalación-rápida)
2. [Plugin para OpenCode](#2-plugin-para-opencode)
3. [Plugin para Claude Code](#3-plugin-para-claude-code)
4. [Servidor MCP por stdio](#4-servidor-mcp-por-stdio)
5. [Verificación](#5-verificación)
6. [Solución de Problemas](#6-solución-de-problemas)
7. [Memory Protocol](#7-memory-protocol)
8. [Mantenimiento de Memoria](#8-mantenimiento-de-memoria)
9. [Grafo de Código (mem index)](#9-grafo-de-código-mem-index)
10. [Optimización de Contexto (mem pack)](#10-optimización-de-contexto-mem-pack)
11. [Registro Multi-Agente (detalle completo)](#11-registro-multi-agente-detalle-completo)
12. [Seguridad](#12-seguridad)
13. [Stack Técnico](#13-stack-técnico)
14. [Portabilidad](#14-portabilidad)
15. [Modo Plan Determinista (mem doctor)](#15-modo-plan-determinista-mem-doctor)
16. [Benchmark de tokens (mem usage)](#16-benchmark-de-tokens-mem-usage)
17. [Revisión adversarial por consenso](#17-revisión-adversarial-por-consenso-mem-review)
18. [Octopus AAR](#18-octopus-aar)
19. [Compresión nativa de contexto](#19-compresión-nativa-de-contexto)
20. [Socratica: refinamiento de prompts](#20-socratica-refinamiento-de-prompts-mem-socratica)
21. [Supertools expand](#21-supertools-expand-mem-expand)
22. [HCD: Harness Continual Development](#22-hcd-harness-continual-development-mem-hcd)
    - [Subagente splash: revisor sin contexto](#subagente-splash-revisor-sin-contexto-hcd-047-hcd-051)

---

## 1. Instalación Rápida

### Opción A: instalador universal de consola (recomendado)

Deja el binario `mem` en el PATH, sin compilar. Linux, macOS y Windows.

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/Sayoner-000/gomemory/main/scripts/install.sh | bash
```

En Windows, descarga `mem_windows_amd64.zip` del último release, verifica su
SHA-256 con `checksums.txt` y deja `mem.exe` en el PATH. Los comandos de
PowerShell están en [`INSTALLATION.md`](../INSTALLATION.md).

Luego, en tu proyecto:

```bash
cd tu-proyecto
mem setup-mcp --scope global
mem --help
```

El registro global configura MCP y las integraciones de ciclo de vida disponibles
una sola vez para todos los proyectos. El almacén global y las memorias iniciales
del proyecto se crean de forma diferida en el primer uso.

Cursor no tiene un ámbito global compatible. Configúralo en el proyecto que lo
use:

```bash
mem setup-mcp --scope project --agents cursor --target .
```

**Instalación guiada.** Con una terminal interactiva, `mem install .` pregunta,
en este orden: qué agentes conectar (los que tienes instalados salen ya
marcados), dónde instalar el binario (solo si no hay `mem` global: global,
recomendado, o una copia en el proyecto), el alcance de la configuración (este
proyecto o global para tu usuario), y muestra un resumen para confirmar antes de
escribir nada. Solo se configuran los agentes elegidos. La selección se guarda
en `.memory/settings.json` (`agents`, `agent_scope`) y la reutilizan las
reinstalaciones, incluida la que hace `mem update`, sin volver a preguntar. En
scripts y CI: `mem install . --yes` (agentes detectados; si no se detecta
ninguno, los que se configuraban siempre), `--agents claude,codex` y
`--scope project|global`. Sin terminal interactiva nunca pregunta. El
instalador de consola (`install.sh`) ofrece esta instalación
guiada al terminar si estás dentro de un repositorio git. `mem update` también
pide confirmación con terminal interactiva (`--yes` para omitirla).

**Skills globales tras `mem update`.** Desde la v2.74.3 (HCD-112), el refresco
de proyecto que hace `mem update` también actualiza las skills que solo instala el
alcance global (`gitlab-release`, `adversarial-consensus-review`,
`defensive-qa-audit`, `data-intensive-design`, `socratica`,
`atomic-decomposition` y `constitution`). Solo lo hace donde ya hay una copia
íntegra con su marca `.gomemory-skill.json`; no instala skills en agentes donde
no estaban y conserva, con un aviso, las copias editadas, sin marca o
enlazadas. Para instalarlas donde falten, usa `mem setup-mcp --scope global`.

`mem install .` sigue disponible como flujo autocontenido por proyecto. Usa el
binario global (`mem` en el `PATH`), configura MCP, instala los plugins y hooks
compatibles, inicializa las reglas de trabajo y la constitución en memoria, y
distribuye las extensiones opcionales.

**Un solo binario.** Con `mem` en el `PATH`, `install` ya no copia el binario al
proyecto, y una copia `./mem` que dejaran versiones anteriores se retira sola
(al instalar o al abrir una sesión del agente), con un aviso de una línea. Así
todos los proyectos usan la misma versión y `mem update` los actualiza todos de
una vez; ejecutado desde una copia local, `mem update` actualiza el global. Solo
si no hay `mem` en el `PATH` el proyecto conserva su propia copia. Para
reconocer la copia, gomemory la ejecuta con `version`. En Windows el ejecutable
puede quedar bloqueado un instante después, así que desde la v2.49.2 el borrado
lo reintenta durante 2 segundos antes de dar el aviso «no se pudo retirar».

**Aviso de versión nueva.** Gomemory consulta en segundo plano la última versión
estable y guarda el resultado durante 24 horas en `update-check.json` del almacén
global. Los comandos interactivos de `mem` muestran el aviso en la salida de
error sin alterar JSON ni NDJSON. El hook de inicio y la herramienta MCP
`get_context` comparten el aviso por versión y sesión. Si la consulta aún no ha
terminado, el aviso puede aparecer en la próxima invocación:
`gomemory vX disponible (tienes vY) → mem update`. No instala nada por sí solo.
Desactívalo en todo tu usuario con `GOMEMORY_NO_UPDATE_CHECK=1` (útil en CI) o en
un proyecto con `"update_check_disabled": true` en `.memory/settings.json`;
desactivado no hace ninguna llamada de red. `mem doctor` muestra el binario
global, las copias locales que queden y el estado de la última consulta.

**Cómo se consulta la última versión.** `mem update` y el aviso de versión leen
la redirección de `github.com/Sayoner-000/gomemory/releases/latest`, que no
cuenta para el límite de la API de GitHub. Solo si esa redirección no da un tag
`vX.Y.Z` consultan la API. Sin autenticar, la API admite 60 peticiones por hora
por IP, y detrás de una IP compartida (NAT de empresa, VPN, runner de CI) pueden
agotarlas otros: la consulta falla con HTTP 403. Si defines `GITHUB_TOKEN`, la
API se consulta con ese token y aplica el límite de tu cuenta. El token solo se
envía a la API, nunca a la descarga de releases.

**Integridad.** `mem update` verifica el SHA-256 del archivo descargado con el
`checksums.txt` de la release antes de sustituir el binario; si no coincide o no
existe, aborta sin tocar nada. También limita lo que acepta de la red, con los
mismos topes que el instalador: 128 MiB el archivo, 256 MiB lo expandido y 1 MiB
los metadatos y `checksums.txt`. Superar un tope aborta sin tocar el binario. No crea archivos `AGENTS.md` ni `CLAUDE.md`. Si encuentra artefactos
gestionados por instalaciones antiguas, los respalda y retira.

Las reglas llegan al agente **íntegras** en cada `get_context()`; la constitución
se consulta bajo demanda con `mem constitution` o el atajo `/constitution`.
Ambas son del equipo, no de la herramienta: `mem docs` las exporta, importa y
restaura (ver *Documentos fijados*).

Para una integración por proyecto de Claude Code u OpenCode también puedes usar
`mem setup claude-code` o `mem setup opencode`.

### Opción B: desde el fuente

```bash
go build -o mem ./infrastructure/
./mem setup opencode      # o claude-code
./mem --help
```

### Hooks portables

Los hooks son subcomandos del binario, como `mem hook session-start`,
`post-compact`, `turn-end` y `subagent-stop`. No usan scripts shell, `curl` ni
un servidor HTTP. `mem install .` o `mem setup claude-code` los registra en el
proyecto; `mem setup-mcp --scope global` registra los disponibles en el ámbito
del usuario.

### Prerrequisitos

- Para la Opción A: ninguno (binario autocontenido).
- Para la Opción B: Go 1.27+.
- OpenCode 1.17+ o 2.x (para el plugin OpenCode; ver §2, Versiones soportadas), Claude Code (para hooks/plugin).
- No se necesita CGO.

---

## 2. Plugin para OpenCode

### Instalación

```bash
mem setup opencode
```

Esto:

1. Copia `infrastructure/plugin/opencode/gomemory.ts` a `~/.config/opencode/plugins/gomemory.ts` (archivo suelto: OpenCode descubre plugins como archivos en `plugins/`, no en subcarpetas)
2. Crea/actualiza el `opencode.json` **del proyecto actual** con la entrada `mcp.gomemory` (usa `mem setup-mcp --scope global --agents opencode` en vez de esto para registrar el MCP una sola vez, en `~/.config/opencode/opencode.json`, para todos los proyectos)
3. El plugin se activa automáticamente al iniciar OpenCode, que lo descubre solo, sin que ningún `opencode.json` lo referencie explícitamente

### Verificación

```bash
ls ~/.config/opencode/plugins/
# Debería ver: gomemory.ts

cat opencode.json   # o ~/.config/opencode/opencode.json si usaste --scope global
# Buscar la clave "mcp" conteniendo "gomemory"
```

### Qué Hace el Plugin

- **Hooks directos**: invoca `mem hook <evento>` (sin servidor HTTP ni puerto)
- **Session lifecycle**: Crea sesión al iniciar, cierra al terminar
- **Memory Protocol**: Inyecta reglas de memoria en el system prompt
- **Context injection**: Provee contexto de sesiones previas al arrancar
- **Compaction recovery**: Recupera estado después de compactación
- **Context enrichment**: ToolSearch instruction en el primer prompt

### Versiones soportadas (OpenCode 1.x y 2.x)

El mismo `gomemory.ts` sirve para las dos generaciones de OpenCode. OpenCode 2.x
exige un `export default { id, setup }`; OpenCode 1.x llama a `server` de ese
mismo objeto. Verificado con los binarios reales 1.17.0, 1.18.20, 1.18.32 y
2.0.16.

- **Actualizar de OpenCode 1.x a 2.x**: si el plugin se instaló con una versión
  de gomemory anterior a esta, OpenCode 2.x muestra `Server plugin error …
  Plugin must export a default definition with an id and an effect or setup
  function`. Reinstálalo con `mem setup-mcp --scope global --agents opencode`
  y reinicia OpenCode. No hace falta nada más: OpenCode 2.x traduce por su
  cuenta las entradas `mcp` y `permission` que escribe gomemory.
- **Diagnóstico**: `mem doctor` informa la versión detectada, si el plugin
  instalado carga en ella y qué hacer si no carga.
- **Plugins ajenos**: si OpenCode 2.x muestra el mismo error para un plugin
  que no es `gomemory.ts`, hay que actualizarlo en su propio proyecto.
  `mem doctor` los lista, pero no los modifica.
- En OpenCode 2.x el fin de turno llega como `session.execution.*` y las tools
  `shell`/`subagent` reemplazan a `bash`/`task`. El plugin lo traduce solo, así
  que el checkpoint automático y la captura de subagentes funcionan igual.
- En OpenCode 2.x las tools MCP se exponen en Code Mode: el agente las llama
  dentro de la tool `execute` como `tools.gomemory.<tool>` (y
  `tools.codegraph.codegraph_explore`), no como `gomemory_<tool>`. El plugin
  inyecta el protocolo y la regla Octopus con esos nombres; si un servidor se
  configura con `codemode: false`, vuelven a ser `gomemory_<tool>`. La tool de
  subagentes de 2.x exige `agent` (por ejemplo `general`), `description` y
  `prompt`.

### Para qué sirve cada evento de OpenCode

El plugin `gomemory.ts` mapea los eventos de OpenCode al binario `mem`, en
paralelo a los hooks de Claude Code (misma lógica, resuelta en Go):

| Evento OpenCode | Invoca | Función |
|-----------------|--------|---------|
| `session.created` | `mem session start` | Abre la sesión de gomemory |
| `session.idle` | `mem hook turn-end` (stdin) | Checkpoint de actividad del turno (archivos/comandos) |
| `session.compacted` | `mem hook compact-summary` + `mem hook post-compact` | Guarda el resumen disponible y prepara la recuperación posterior |
| `session.deleted` | — | Libera el estado temporal que el plugin mantenía para esa sesión |
| `chat.message` | `mem hook socratica-decide` + `mem hook prompt` (stdin) | Aplica la decisión de Socratica tomada en Go (añadir la directiva o reenviar el texto aprobado; sin respuesta válida no toca el mensaje) y persiste el prompt del turno como provenance (`origin_prompt`) |
| `experimental.chat.system.transform` | `mem context` + hooks de recordatorio | Inyecta protocolo, contexto, recuperación pendiente y avisos del turno |
| `experimental.session.compacting` | `mem hook compaction-context` | Entrega al compresor la memoria de la sesión activa antes de compactar |
| `tool.execute.after` (`task`) | `mem hook subagent-stop` | Captura aprendizajes estructurados del resultado de un subagente |
| `tool.execute.after` (resto) | `mem hook tool-output opencode` | Solo con `tool_output_compression` activo: comprime la salida con ganancia recuperable (best-effort, §19) |
| `dispose` | `mem session end` | Cierra la sesión al descargarse el plugin |

---

## 3. Plugin para Claude Code

### Instalación

```bash
mem setup claude-code
```

Esto:

1. Copia el skill de memoria a `.claude/plugins/gomemory/skills/memory/SKILL.md`.
2. Escribe `.mcp.json` en la raíz con el server MCP `gomemory` (referencia
   **portable**: `command: "mem"` por PATH, no una ruta absoluta de máquina).
3. Registra **hooks portables** en `.claude/settings.json`: cada evento de Claude
   Code apunta a un subcomando del binario (`mem hook <evento>`), no a scripts
   `.sh`. No dependen de `bash`/`curl` ni del servidor HTTP y corren igual en
   Windows.

### Para qué sirve cada hook

| Evento | Subcomando | Función |
|--------|-----------|---------|
| `SessionStart` (`startup\|resume\|clear`) | `session-start` | Abre la sesión de esta conversación si no la tiene **e inyecta el contexto de sesiones previas**. También anota qué conversación atiende el proceso del agente, para que su MCP y su CLI usen la misma sesión. El agente arranca recordando el proyecto. |
| `SessionStart` (`compact`) | `post-compact` | Después de compactar, reinyecta recuperación + memoria de sesión + contexto indexado y reactiva las tools MCP diferidas. |
| `PostCompact` | `compact-summary` | Persiste el resumen producido por la compactación sin cerrar la sesión. |
| `SessionEnd` | `session-end` | Cierra la sesión de esta conversación como **red de seguridad** (acepta `summary` por stdin), aunque el modelo no llame `end_session`. Nunca cierra la de otro agente que trabaje en el mismo proyecto. |
| `UserPromptSubmit` | `user-prompt-submit` | En el **primer** prompt activa las tools MCP de memoria e inyecta el recordatorio del protocolo; luego es pasivo. Con `--agent codex`, el primer prompt pide `get_context()` sin `ToolSearch`, que Codex no tiene. En **cada** prompt persiste el texto del turno como provenance (`origin_prompt`) de lo que se guarde y, si la intercepción de Socratica está activa para el agente, añade la directiva para refinarlo (§20); la procedencia de los textos de Socratica se limpia. En OpenCode el equivalente es `chat.message` → `mem hook prompt`, y el plugin aplica la decisión de `mem hook socratica-decide`. |
| `SubagentStart` | `subagent-start` | Inyecta un aviso mínimo de solo lectura para el subagente (sin transferir el volcado completo de memorias) y preserva la trazabilidad de la delegación. Con `agent_type` `splash` no emite nada: ese revisor arranca sin memoria (HCD-047). |
| `SubagentStop` | `subagent-stop` | Registra la actividad del subagente y captura los ítems válidos de su sección de aprendizajes. |
| `Stop` | `turn-end` | Al terminar cada turno, registra automáticamente (sin gastar tokens del agente) qué archivos se editaron y qué comandos corrieron, como memoria tipo `checkpoint`. Turnos de puro chat no generan nada. En OpenCode el equivalente es el evento `session.idle`. |

**Varios agentes en el mismo proyecto (v2.49.0).** Cada conversación tiene su
propia sesión, su registro de lo ya entregado y su estado por turno en
`.memory/conversations/<id>/`. Antes compartían todo eso: cuando un agente
arrancaba o cerraba, al otro le volvían a llegar el contexto y el bootstrap.
Un proceso sabe a qué conversación pertenece por el `session_id` de su hook o
por el enlace que SessionStart deja para el proceso del agente. Si ambos faltan,
puede usar `GOMEMORY_CONVERSATION_ID`, descrita abajo. Sin esas identidades usa la
sesión de proyecto sin conversación, la misma para todos. Las sesiones que
llevan más de 4 horas sin actividad se cierran solas. Desde la v2.49.1 este
enlace también funciona en Windows, a través de `cmd`, PowerShell o `pwsh`.

**Sandboxes sin inspección de procesos.** El enlace de host en Unix necesita
ejecutar `ps`. Si el entorno lo deniega o no lo proporciona, no se reutiliza un
PID sin verificar. El arnés debe enviar `session_id` en cada hook o proporcionar
`GOMEMORY_CONVERSATION_ID` con el mismo identificador de conversación a los
hooks, al MCP y a sus comandos. La precedencia es: hook explícito, enlace de
host vigente, variable de entorno y resolución local. La variable se recorta
en los extremos y se ignora si está vacía; debe cambiar al abrir otra
conversación y no compartirse entre agentes independientes.

**La CLI y la sesión del agente (v2.50.0).** Entre la v2.49.0 y la v2.49.2,
`mem` usaba el TTY como identidad cuando lo ejecutabas en una terminal
(`terminal-ttys017`). Así abría una sesión que el MCP y los hooks no veían, y
mientras estuvo abierta el agente recibía el historial completo en cada
`get_plan_context`. Ahora el TTY no cuenta. Si quieres que una terminal tenga
su propia sesión, fíjala tú:

```bash
export GOMEMORY_TERMINAL=pane-1   # la conversación de esta terminal será terminal-pane-1
```

La variable solo afecta a la CLI y a la TUI; el MCP y los hooks la ignoran. Si
te quedó abierta una sesión `terminal-…` de una versión anterior, se cierra sola
tras 4 horas sin actividad. Para cerrarla antes, usa el mismo nombre que tenía:
`GOMEMORY_TERMINAL=ttys017 mem session end -s "cierre"`.
| `PreToolUse` (`ExitPlanMode`) | `plan-guard` | Valida la forma del plan antes de presentarlo. |
| `PostToolUse` (`ExitPlanMode`) | `plan-approved` | Al **aprobar un plan**, guarda el plan como memoria `decision` de forma determinista, sin depender de que el modelo lo recuerde. Cubre el hueco de `turn-end` (un turno de plan mode no toca archivos ni corre comandos). Cada aprobación (incluidos planes revisados) se acumula. En OpenCode el plugin lo activa al detectar un turno en modo `plan`. |
| `PostToolUse` (`EnterPlanMode`) | `plan-entered` | Inyecta el método de descomposición y el historial antes de redactar el plan. |
| `PostToolUse` (`Bash\|Grep\|Glob\|WebFetch\|WebSearch\|mcp__.*`) | `tool-output claude` | Solo con `tool_output_compression` activo: comprime la salida de esas herramientas con ganancia recuperable (§19). Con el ajuste apagado no se registra. |

> Un hook nunca aborta el arranque del agente: ante un error sale con
> código 0. Los hooks son lo que hace que la memoria "tome todo bien": sin ellos,
> las tools MCP existen pero nadie abre/cierra sesiones ni recupera contexto solo.

### Integridad de los hooks (desde la feature 035)

- **Tope del canal.** Claude Code inyecta enteras las salidas de hasta 10 000
  caracteres. Por encima, el host guarda la salida en un archivo y el modelo
  solo ve una vista previa de unos 2 KB. Cuando gomemory compone varias
  secciones para el mismo canal, las ajusta por prioridad (carga de tools >
  protocolo > Octopus > documento de plan > memoria) y añade «… contexto
  recortado: llama get_context() para el resto». `plan-entered` limita su
  documento a 9500 caracteres por defecto; ese presupuesto es configurable con
  `--budget`.
- **Recorte por entradas (v2.49.1).** Si una sección de memorias no cabe, se
  corta después de la última entrada completa. Antes se perdía la sección
  entera. Las entradas que llegan completas al arrancar quedan anotadas como
  entregadas, y el `get_context` siguiente las sustituye por `⟦ya entregado⟧`.
  Lo que el recorte dejó fuera llega entero. Si te falta algo, pídelo con
  `get_context(full=true)`.
- **Un registro por subcomando.** Los hooks globales (`~/.claude/settings.json`)
  sirven a todos los proyectos. `mem install` registra en el proyecto solo los
  subcomandos que el global no cubre (por ejemplo `tool-output`), y
  `mem update`, incluso ya actualizado, retira del proyecto los duplicados.
  Mientras persista una duplicación, el arranque de sesión te lo avisa a ti (no
  al modelo) y `mem doctor` lo marca con ⚠.
- **Ejecución única.** Si un evento sigue registrado dos veces, la segunda
  invocación paralela sale en silencio. En `UserPromptSubmit`, Claude Code
  también permite descartar una copia que llegue después de terminar la
  primera si ambas traen el mismo `prompt_id`; otro `prompt_id` se procesa
  aunque el texto sea idéntico. El recibo de `prompt_id` vence después de una
  hora. Sin ese identificador, la guarda solo cubre ejecuciones solapadas.
- **Estado por conversación.** El estado de cada turno (huella, recordatorios,
  aviso pendiente) pertenece a la conversación del host (`session_id`; en
  OpenCode, el id de su sesión). Una conversación nueva empieza limpia; una
  reanudación conserva su estado. Un aviso diferido solo se entrega a la
  conversación que lo generó. Al empezar una conversación, una sesión de memoria
  con más de 4 h sin actividad se cierra con su respaldo.
- **Recordatorios por turno.** En Claude Code, el recordatorio de modo plan sale
  al inicio, tras compactar y al entrar en plan, y la regla de Octopus al inicio,
  tras compactar o al cambiar su activación. Codex no avisa al hook de que
  está en modo Plan, así que el recordatorio sale al inicio, tras compactar y
  en los prompts que piden un plan por palabra clave, como mucho una vez cada
  10 prompts. Requiere el hook con `--agent codex`; sin él, sigue en cada
  turno. En OpenCode ambos van en cada turno porque `system.transform` no se
  acumula en el historial.
- **Rastro.** `mem doctor` muestra «protecciones (7 días)»: duplicados
  descartados, salidas recortadas y salidas excluidas de la compresión.

### Verificación

```bash
# Skill instalado
ls -la .claude/plugins/gomemory/skills/memory/

# Hooks portables registrados (deben referenciar `mem hook ...`)
cat .claude/settings.json

# MCP configurado (command: "mem")
cat .mcp.json
```

---

## 4. Servidor MCP por stdio

`mem mcp` ejecuta el servidor MCP mediante JSON-RPC sobre entrada y salida
estándar. El agente lo inicia como subproceso; no hay servicio residente, URL,
puerto TCP ni API key. Los plugins y hooks llaman a `mem hook <evento>` y
acceden al mismo almacén local.

El servidor atiende la revisión 2026-07-28 del protocolo, donde el cliente no
llama a `initialize` y cada solicitud lleva su versión en `_meta`, y también las
revisiones anteriores con `initialize`. `server/discover` anuncia cinco
versiones: 2026-07-28, 2025-11-25, 2025-06-18, 2025-03-26 y 2024-11-05.

Todo resultado que un cliente podría guardar en caché (`server/discover`, las
listas y `resources/read`) lleva `cacheScope: "private"` y `ttlMs: 0`, porque
`mem://context` y `mem://memory/{id}` devuelven memoria del proyecto. El servidor
no anuncia la capacidad `logging`; un cliente antiguo que llame a
`logging/setLevel` recibe un resultado vacío. Los tests de contrato están en
`adapters/primary/cli/cmd_mcp_protocol_2026_test.go`.

---

## 5. Verificación

### Test Rápido

```bash
# 1. Crear/gestionar sesión por CLI
mem session start

# 2. Guardar y buscar una memoria
mem save -t "Prueba" -y learning "Verificación manual del manual"
mem search "Prueba"

# 3. Obtener el contexto del proyecto (markdown)
mem context

# 4. Cerrar sesión con resumen
mem session end -s "Prueba manual completada"
```

`mem session end` también cierra el marcador de conversación local. El hook
`mem hook session-end` aplica la misma limpieza, para que un inicio posterior
sin `session_id` no herede el marcador de la sesión anterior. El resumen que
muestra al cerrar es el que quedó guardado (ya protegido), no el argumento
crudo.

### Tests Automatizados

```bash
go test ./... -v
```

### Verificar Compilación

```bash
go build -o mem ./infrastructure/ && echo "OK"
go vet ./... && echo "OK"
```

---

## 6. Solución de Problemas

### Error: "plugin directory not found"

```bash
# Asegúrate de compilar desde la raíz del proyecto
ls infrastructure/plugin/opencode/gomemory.ts   # debe existir
ls infrastructure/plugin/claude-code/         # debe existir
```

### El agente no muestra el servidor MCP

```bash
# El MCP va por stdio. Verifica que `mem` esté en el PATH y que la
# configuración del agente ejecute `mem mcp`.
which mem
mem doctor
```

### El Plugin OpenCode No se Activa

```bash
# Verificar que el plugin está instalado (archivo suelto, no subcarpeta)
ls ~/.config/opencode/plugins/gomemory.ts

# Verificar la config resuelta (mergea global + proyecto)
opencode debug config

# Reinstalar si es necesario
mem setup opencode
```

### El Plugin Claude Code No se Activa

```bash
# Verificar archivos instalados
ls .claude/plugins/gomemory/

# Verificar que .mcp.json apunta al binario correcto en esta máquina
cat .mcp.json

# Reinstalar
mem setup claude-code
```

### Otros problemas comunes

| Problema | Solución |
|----------|----------|
| `/mcp` no muestra el servidor | Ejecutar `mem doctor`, comprobar que `mem` esté en el PATH y volver a registrar con `mem setup-mcp`. Reiniciar el agente. |
| `mem install` falla | Verificar que `mem` esté en el PATH: `which mem` (Linux/macOS) o `where mem` (Windows). |
| Memoria no se persiste entre sesiones | Ejecutar `mem project` y comprobar permisos sobre el directorio de datos global mostrado. Usar `mem doctor` para revisar los hooks. |
| Binario no encontrado después de instalar | Agregar al PATH: `export PATH="$HOME/.local/bin:$PATH"` (Linux/macOS). |
| `mem update` en Windows | Desde la v2.36.3 se actualiza solo: si el binario está en ejecución, lo aparta como `mem.exe.old` y publica el nuevo; la siguiente actualización retira el `.old`. Si queda un `mem.exe.old`, se puede borrar a mano cuando no haya ningún `mem` en marcha. |
| Contexto muy grande | Ejecutar `mem gc` para limpiar memorias antiguas (retención de 90 días por defecto). |
| Base de datos corrupta | Restaurar desde un bundle creado con `mem export`; `mem compact` solo recupera espacio y no repara corrupción. |

---

## 7. Memory Protocol

El Memory Protocol es un conjunto de reglas que le dicen al agente cuándo
guardar, buscar y cerrar sesión de memoria.

- **Con integración de ciclo de vida (OpenCode, Claude Code, Codex, Antigravity CLI)**: se
  inyecta automáticamente y los hooks registran la actividad compatible.
- **Solo MCP (Cursor)**: el servidor MCP entrega el
  protocolo en la respuesta `initialize`, así que cualquier cliente MCP lo
  recibe sin archivos en el repositorio. `mem setup-mcp --scope global` ya no
  escribe en los archivos de instrucciones: retira, con copia, los bloques
  completos que dejaron versiones anteriores.

### Save Triggers

El agente guarda memoria automáticamente después de:
- Decisiones de arquitectura
- Corrección de bugs (incluye causa raíz)
- Convenciones o patrones establecidos
- Descubrimientos no obvios sobre el código
- Preferencias o restricciones del usuario

### Search Triggers

El agente busca memoria:
- **Reactivo**: cuando preguntas "recuerdas...?" o similar
- **Proactivo**: al iniciar tareas que podrían solaparse con trabajo previo

### Progressive Disclosure (3 Capas)

Aplicado por el propio servidor sobre el texto emitido (no depende del agente):

1. `search_memories()` / `list_memories()`: extractos compactos (~160 chars) con id
2. `get_memory(id)`: contenido completo solo cuando es necesario (capa 3)
3. `get_context()` acotado por presupuesto: entradas largas truncadas con puntero
   `get_memory <id>`; protocolo y conflictos nunca se recortan

### Session Close

Al terminar, el agente registra un resumen estructurado: Objetivo, Hallazgos,
Logrado, Próximos pasos, Archivos.

### Compaction Recovery

Después de compactación, el agente persiste resumen y recupera estado antes
de continuar. Además, al cerrar cada turno, si la huella emitida por gomemory
supera el umbral, el hook sugiere de forma **neutral** compactar el contexto
(nunca ejecuta comandos: solo señala).

### Compactación sin pérdida de memoria

La compactación de la conversación la dispara siempre el cliente (automática
o manual); gomemory nunca la ejecuta. Lo que hace es que ninguna compactación
pierda lo que la memoria registró en la sesión:

- **Antes de compactar** (en los clientes que lo permiten): el compresor
  recibe un bloque breve con las memorias de esta sesión (no del proyecto
  entero), cada una con un puntero `get_memory <id>` para el detalle íntegro,
  más la orden de guardar el resumen compactado.
- **Después de compactar**: el agente recibe, en orden, los pasos de
  recuperación, esa misma memoria de la sesión, y el contexto de proyecto en
  modo índice (solo títulos y punteros, nunca contenido íntegro).
- **El resumen compactado queda guardado**: llama a `save_session_summary`
  (herramienta nueva, complementa a `end_session`) sin cerrar la sesión, a
  diferencia de `end_session`, que sí la cierra. En los clientes que entregan
  el resumen directamente al hook, gomemory lo guarda por su cuenta, sin
  esperar a que el agente lo haga.
- **Captura pasiva de aprendizajes**: al terminar un subagente, si su mensaje
  final trae una sección `## Aprendizajes clave` (o `## Key Learnings`, en
  español o inglés, con viñetas o numerada), cada ítem se guarda solo, sin
  duplicados y sin que el agente gaste tokens en pedirlo.
- **Aviso opcional al agente** (`compact_agent_notice`, opt-in): al superar el
  umbral de compactación, además del aviso que ya ves tú, el agente recibe un
  recordatorio breve de guardar lo pendiente. Nunca bloquea ni prolonga el
  turno.

Qué capacidad usa cada cliente instalado se ve con `mem doctor`. Que un
cliente no ofrezca una capacidad no rompe nada: el respaldo (los pasos de
recuperación, el aviso a la persona) sigue funcionando igual.

### Huella de contexto (tunables)

Para bajar el costo de tokens de la sesión, gomemory emite lo mínimo desde el
inicio. Ajustable en `.memory/settings.json`, o directamente desde la TUI
(pantalla de Configuración): los tres valores son editables ahí, sin salir a
editar el JSON a mano.

| Clave | Efecto | Default |
|-------|--------|---------|
| `budget` | Techo de `get_context` en caracteres (`< 0` = sin límite) | `24000` (~6k tokens) |
| `compact_threshold` | Huella emitida/sesión que dispara el recordatorio (`<= 0` = off) | `48000` |
| `compact_agent_notice` | Aviso de preparación al agente al superar `compact_threshold`, además del aviso a la persona | `false` |
| `dedup_window_days` | Ventana del dedup por identidad (`<= 0` = off; `topic_key` sigue activo) | `7` |

La deduplicación en la fuente evita filas casi idénticas: guardar una memoria con
un `topic_key` ya usado (o el mismo tipo+título dentro de la ventana) **actualiza**
la existente en vez de crear otra.

### Aviso de posible duplicado al guardar (feature 031)

`save_memory` y `mem save` comparan la memoria nueva con las existentes del
mismo tipo, sin contar checkpoints, y avisan de hasta tres casi-duplicados. La
memoria **se guarda siempre**: el aviso orienta, no bloquea.

```
✓ Memoria guardada (id=213)
⚠ Posible duplicado de #207 «ACR proyecto completo…» (similitud título 1.00 · contenido 0.31) — si es el mismo tema, repite con topic_key o revisa get_memory 207
  (similitud léxica de palabras: no afirma que sea el mismo tema)
```

- En `mem save`, el aviso sale por **stderr**. stdout y el código de salida no cambian.
- No avisa cuando el guardado actualizó una memoria existente, sea por un `topic_key` ya usado o por un título idéntico dentro de la ventana de dedup.
- Si el candidato tiene `topic_key`, el aviso sugiere reutilizarlo.
- Si no se pudo comprobar, lo dice: `ℹ Comprobación de duplicados no realizada (<motivo>): la memoria se guardó igual`. Un silencio nunca significa "no se comprobó".
- Umbrales: título ≥ 0.70 o título+contenido ≥ 0.25 (Jaccard). Se midieron el 2026-09-13 sobre 82 memorias: 4.9 % de avisos, con el par duplicado conocido detectado. Se recalibran con `GOMEMORY_CALIBRATION_DB=<mem.db> go test -tags calibration -run TestSaveGateCalibration -v ./tests/integration/`, que abre el almacén en solo lectura.

**Alcance**: una similitud léxica no demuestra que las dos memorias traten el mismo tema.

### Anclas sin evidencia (feature 031)

`get_context` contrasta el `filepath` de todas las memorias (no checkpoint)
con el disco y, si hay código indexado, con el índice. Solo "no existe" cuenta
como ausencia; un error de permisos o de E/S deja el ancla como no verificable:

| Grado | Cuándo | Se lista |
|-------|--------|----------|
| vigente | el archivo existe | no |
| movida | falta, y su nombre aparece en una sola ruta del índice | sí, con esa ruta |
| movida (ambigua) | falta, y su nombre aparece en varias rutas | sí, sin afirmar ninguna |
| huérfana candidata | falta y no aparece | sí |
| no verificable | ruta vacía, absoluta fuera del proyecto o un directorio | no |

Se listan como máximo 8 entradas en `## 🧭 Anclas sin evidencia`, dentro del
presupuesto del contexto. Sin índice de código, solo se mira el disco y la
sección lo declara.

**Alcance**: un ancla sin evidencia es una hipótesis, no una orden de
borrado. El índice puede estar desactualizado, y una ruta como `HEAD` puede no
ser un archivo. Verifica y usa `judge_memories` o `forget_memory`.

### Masa de memorias y `mem mass` (feature 031)

La masa es un PageRank personalizado sobre el grafo de memorias. Se reinicia
en unas semillas:

- en `get_context` y en `mem mass` sin tarea: las memorias de la sesión activa; si no hay ninguna, todas por igual;
- con `mem mass --task T` y en `pack_build`: los resultados de la búsqueda, con peso 1/(posición+1).

Las aristas `related`, `compatible` y `scoped` van en los dos sentidos, con
peso igual a su confianza. `supersedes` solo lleva masa del sustituido al
vigente. Los veredictos (`conflicts_with`, `not_conflict`), los checkpoints y
las memorias borradas no transportan masa.

- La sección `🔗 Sinapsis` se ordena por la masa de sus dos extremos (en empate, la relación más reciente primero) y termina con una leyenda.
- `mem mass [--task T] [--top N]` imprime el ranking (15 por omisión). Es determinista: la misma base da la misma salida.
- `pack_build` y `mem pack build` añaden hasta 5 vecinas opcionales de mayor masa al final del paquete, que son lo primero que se descarta por presupuesto.

**Alcance**: la masa mide centralidad en el grafo de memorias alrededor de las
semillas. No mide importancia ni corrección. Una memoria sin enlaces conserva
solo su cuota de semilla, por relevante que sea.

---

## 7bis. Documentos fijados: reglas y constitución

gomemory siembra dos memorias la primera vez que se usa en un proyecto:

| Alias | Documento | Tipo | Cómo llega al agente |
|---|---|---|---|
| `rules` | Reglas de trabajo | `preference` | **Íntegra** en cada `get_context()`, en su propia sección |
| `constitution` | Constitución técnica | `architecture` | Bajo demanda: `mem constitution` o `/constitution` |

La diferencia es deliberada. Las reglas de trabajo dicen *cuándo* planificar,
*cómo* verificar y *cómo* tratar un bug: hacen falta en cada sesión, así que son
la única excepción declarada al recorte por presupuesto de `get_context()`. La
constitución dice *cómo* escribir código: son cientos de líneas que no tiene
sentido pagar en cada arranque.

### El contenido es del equipo, no de la herramienta

Lo que gomemory trae es un **punto de partida**, no doctrina. Sin una vía cómoda
de reemplazo, sembrar reglas convertiría a la herramienta en autora de las normas
del equipo, y la memoria dejaría de ser un contenedor neutral.

```bash
mem docs list                                  # qué hay y en qué estado
mem docs export rules -o reglas.md             # exportar el contenido vigente
$EDITOR reglas.md
mem docs import rules reglas.md                # aplicar el del equipo
mem docs reset rules                           # volver al de por defecto
```

`mem docs list` distingue tres estados, derivados comparando con la plantilla
embebida: `sin sembrar`, `por defecto` y `personalizado` (con su fecha).

Las reglas por defecto (`workrules-v4` desde la 2.60.0) tienen cuatro bloques:
evidencia antes que cambios, proceso, herramientas nativas y grafo, y memoria y
contexto. La v4 añade que antes de editar, aunque sea una línea, el agente
consulta el grafo sobre lo que cambia para conocer el proyecto, quién lo llama y
su impacto, y que usa el grafo antes de cualquier búsqueda de texto. También
pide editar con la herramienta nativa los archivos de texto del proyecto, y
buscar decisiones previas en `search_memories` y en `hcd/` cuando
`mem hcd history` no devuelve nada. Los proyectos con la v3 sin editar la
reciben con `mem update` o al arrancar el servidor MCP. Cierran con un glosario de siglas (ACR, ADM, HCD) para que el agente
invoque la skill correspondiente sin preguntar qué significa cada una. Son
genéricas para cualquier harness: hablan de "la herramienta nativa de lectura
del harness" y dejan que el mensaje del hook nombre la concreta. Como gomemory
entrega reglas, baseline y protocolo en cada sesión, no hacen falta `AGENTS.md`
ni `CLAUDE.md`.

Lo mismo desde la TUI: `mem` → pantalla de configuración → `Actualizar Reglas IA`
o `Actualizar Constitución`, con **ver, exportar, importar y restaurar**. Las
mismas cuatro operaciones por las dos superficies.

### Garantías

- **Lo que el equipo editó nunca se sobrescribe.** Reinstalar o actualizar no
  pisa un documento personalizado, ni con una plantilla más nueva del binario.
- **Una semilla sin ediciones se mantiene al día sola.** Si el documento es,
  intacto, una plantilla que trajo una versión anterior de gomemory, `mem update`
  (y también `mem install`, `mem seed` o el arranque del servidor MCP) lo
  actualiza a la plantilla del binario nuevo. gomemory reconoce sus plantillas
  anteriores por su huella SHA-256, así que cualquier cambio del equipo, por
  pequeño que sea, marca el documento como personalizado. En ese caso la
  actualización lo deja como está y avisa que hay una versión nueva; adoptarla
  es decisión del equipo:

  ```bash
  mem docs export constitution -o respaldo.md   # guardar la versión del equipo
  mem docs reset constitution                   # adoptar la versión por defecto nueva
  ```

  El mismo criterio se aplica a la copia de spec-kit que deja
  `mem constitution --sync` en `.specify/memory/constitution.md`: si está intacta
  se refresca, y si el equipo la editó se avisa sin tocarla.
- **Importar no forma sinapsis automáticas.** El documento importado no se
  enlaza con las memorias de la sesión.
- **La depuración de secretos sigue activa.** Un token pegado por error en el
  archivo importado no se persiste.
- **Un import fallido no destruye nada.** Contenido vacío o ilegible se rechaza
  con su motivo y el documento anterior queda intacto.

### Más allá del catálogo

El catálogo es una comodidad, no un límite. Para cualquier otro documento:

```bash
mem docs import --topic "equipo:runbook" runbook.md
```

### Relación con `mem export` / `mem import`

No se solapan y ambos siguen disponibles: `mem export` vuelca **toda** la memoria
y sus relaciones en un JSON para moverla entre proyectos o máquinas; `mem docs
export` saca **un** documento en texto plano para editarlo a mano.

---

## 8. Mantenimiento de Memoria

Cuando el almacén global de memoria crece demasiado, gomemory ofrece
cinco acciones de mantenimiento, disponibles por CLI y, salvo desinstalar,
también desde la TUI (tecla `m`). Ninguna se expone vía MCP: son operaciones
administrativas que exigen confirmación humana explícita.

### Purgar memorias

```bash
mem purge                                  # Purga el proyecto actual (pide confirmación)
mem purge --type bugfix                    # Solo memorias de un tipo
mem purge --older-than-days 90             # Solo memorias más viejas que N días
mem purge --all --yes                      # TODOS los proyectos, sin prompt (scripts)
```

Por defecto el alcance es el proyecto actual (FR-003); `--all` requiere pasarse
explícitamente para afectar todos los proyectos del archivo. Al borrar una
memoria también se limpian las relaciones (`mem compare`) que la referencian,
su entrada del índice de búsqueda y sus copias exactas comprimidas.

Purgar reescribe la base con `VACUUM`: al terminar, el texto ya no está en
`mem.db` ni en su WAL. Si otra conexión o proceso la retiene, el comando termina
con éxito y avisa por stderr de que el texto sigue en disco; repite `mem compact`
cuando termine. Un bloque comprimido que solo incluya el texto dentro de otro
sobrevive hasta caducar, a los 7 días, y sesiones, evidencia HCD y Socrática no
se modifican. El detalle está en [DATABASE.md](DATABASE.md#borrado-de-memorias).

### Compactar el almacenamiento

```bash
mem compact
```

Ejecuta `VACUUM` y vacía el WAL para recuperar el espacio y retirar el texto de
borrados previos. Nunca elimina memorias: reporta el tamaño de la base y su WAL
antes y después. Si otra conexión retiene el WAL, sale con 0, no informa espacio
liberado y avisa por stderr de que el texto sigue en disco.

### Garbage collection a demanda

```bash
mem gc                                     # 90 días de retención por defecto
mem gc --older-than-days 180 --all --yes
```

Limpieza por antigüedad, reutilizando la misma lógica de `purge`. Solo se
ejecuta cuando el usuario lo pide explícitamente, nunca en segundo plano.

### Retirar stores vacíos del almacén global (`mem gc --empty-stores`)

Cada directorio donde se ejecuta `mem` tiene su store en
`DataHome/projects/<clave>`. Con el tiempo se acumulan stores de carpetas
temporales o de pruebas que nunca guardaron nada. En la máquina de desarrollo
eran 661 de 926, unos 344 MB.

```bash
mem gc --empty-stores          # lista los retirables con su tamaño y pide confirmación
mem gc --empty-stores --yes    # retira sin preguntar
```

Un store se retira solo si cumple todo esto:

- no es el del proyecto actual;
- no tiene archivo `root`, que es como `mem install` registra un proyecto
  instalado;
- ni `mem.db` ni `mem.db-wal` cambiaron en los últimos 7 días;
- sus únicas filas están en tablas que se regeneran solas (índice de código,
  búsqueda, entregas por sesión, actividad de canal, estadísticas de
  compresión). Una memoria, una sesión, una unidad HCD, un registro de uso o
  una tabla que esta versión no conoce lo dejan fuera.

La evaluación abre cada base en solo lectura y no cambia `mem.db` ni su WAL.
Antes de borrar, comprueba que ningún proceso tiene la base abierta: en Linux y
macOS con el bloqueo que SQLite mantiene en `mem.db-shm`, y en Windows porque no
se puede renombrar una base abierta. Esos stores se informan como «en uso» y
se conservan. Si lo que falló fue el renombrado, la línea dice
«en uso o no se pudo renombrar» y añade la causa entre paréntesis, por ejemplo
`permission denied`: así se distingue una base abierta de un problema de permisos o del
sistema de archivos. El store se renombra a `DataHome/retiring/` y se borra desde ahí;
si el borrado queda a medias, la siguiente ejecución termina el trabajo. Las
copias de `DataHome/backups/` no se tocan. Si no se retira ninguno, la salida lo
dice y no anuncia éxito.

`--empty-stores` no se combina con `--older-than-days`, `--project`, `--all`
ni `--type`, que se refieren a memorias (código de salida 2). `mem doctor`
informa cuántos stores se pueden retirar y cuánto ocupan (clave `empty_stores`
en `--json`). No cuenta como problema y `mem doctor --fix` no los borra.

Un comando mal escrito (`mem comando-inexistente`) ya no crea un store: sale con
el error de siempre sin abrir la base.

### Entregas por sesión

gomemory anota, por sesión, qué bloques de contexto ya recibió el agente para
no reenviarlos (`delivered_blocks` y `context_deliveries`). Al cerrar la sesión
esas filas se borran, porque nadie las vuelve a leer. Si el borrado falla, la
sesión se cierra igual y las filas quedan para el barrido. El barrido corre una
vez al abrir cada base con la v2.66.0 y después en cada `mem optimize`, que
informa cuántas retiró (también con `--dry-run`).

### Sanear información privada histórica (`mem sanitize`)

Desde la funcionalidad 037 (cierre de la auditoría defensiva), resúmenes de
sesión, razonamientos de relaciones, diagnósticos de canal y el ledger de revisión
(hallazgos, consenso, re-juicios y verificaciones de corrección) se guardan y se
muestran sin regiones `<private>` (también anidadas o sin cierre) ni credenciales
reconocidas. Los registros guardados **antes** ya se muestran depurados, pero en
la base siguen en crudo hasta sanearlos:

```bash
mem sanitize                    # vista previa: categorías, ids y cantidades; no modifica nada
mem sanitize --apply            # aplica el saneamiento del proyecto actual
mem sanitize --apply --json     # informe como un único objeto JSON
mem sanitize --apply --timeout 5m
```

- **Alcance**: solo el proyecto actual. No hay modo "todos los proyectos" ni
  ruta arbitraria a una base. Solo por CLI: no existe herramienta MCP de aplicación.
- **Qué cambia**: únicamente el texto protegido. Identificadores, fechas,
  confianza y texto público se conservan. Los originales comprimidos con contenido
  protegido se eliminan (prometían recuperación exacta). La segunda aplicación no
  produce cambios.
- **Qué no cambia**: las memorias. Una memoria con un `</private>` suelto es el
  remanente de un bloque anidado que una versión anterior cortó a medias; no se
  puede delimitar automáticamente, así que se reporta como `memory_review` para
  revisarla a mano (`mem get <id>`).
- **Archivos controlados**: reescribe los snapshots de `DataHome/backups/<proyecto>`
  por temporal y reemplazo, regenera `.memory/context.md` si contenía contenido
  protegido y compacta la base (`VACUUM` + checkpoint del WAL). Un snapshot de otra
  versión se sanea igual y conserva sus campos. Un enlace o un archivo que no es
  JSON válido no se toca: queda pendiente y se informa. No se crean respaldos crudos.
- **Informe**: `DataHome/maintenance/privacy/<run_id>.json` (permisos 0600), sin
  texto ni fragmentos. Se publica como `pending_cleanup` **antes** de tocar la base
  y solo pasa a `completed` cuando la limpieza se verificó.
- **Ventana de mantenimiento**: detén antes los clientes de gomemory abiertos
  (agentes, servidor MCP, TUI) y reinicia los que usen una versión anterior: un
  lector abierto impide vaciar el WAL y una versión antigua podría volver a escribir
  datos crudos.

| Código | Significado |
| --- | --- |
| 0 | Vista previa correcta o saneamiento y limpieza verificados |
| 1 | `SANITIZE_BUSY`, `SANITIZE_PENDING_CLEANUP`, `SANITIZE_TIMEOUT` o `SANITIZE_FAILED`: repite `mem sanitize --apply` tras resolver la causa indicada |
| 2 | Argumentos inválidos (por ejemplo `--timeout 0s`); no se inició nada |

Límites: el saneamiento no alcanza exportaciones manuales, copias del sistema ni
medios externos, y no promete borrado físico en SSD. Cada informe lo recuerda.

### Optimizar grafos, relaciones e índices (`mem optimize`)

Sanea relaciones huérfanas entre memorias, consolida duplicados, elimina nodos/aristas huérfanos del grafo interno en SQLite, limpia filas huérfanas en el índice FTS5 `code_search` antes de `optimize`, y sanea residuos de snapshots de proveedores externos:

```bash
mem optimize                      # Pide confirmación y ejecuta ámbito completo (all)
mem optimize --dry-run            # Simula y reporta métricas sin aplicar cambios en disco
mem optimize --yes                # Aplica cambios directamente sin preguntar
mem optimize --target internal    # Solo almacén SQLite e índices internos
mem optimize --target external    # Solo proveedores externos (snapshots y locks)
mem optimize --reindex-external   # Reindexa proveedores externos desactualizados
```

- **Ámbito por defecto**: `all` (almacén interno y proveedores externos). Válidos: `all`, `internal`, `external`.
- **Aislamiento por proyecto**: el saneamiento de nodos y aristas de código solo afecta al proyecto actual en SQLite.
- **Entregas de sesiones cerradas**: retira las filas de `delivered_blocks` y `context_deliveries` cuya sesión ya no está abierta, y las cuenta en el informe.
- **Índice de búsqueda de memorias** (HCD-087): vuelve a indexar las memorias que no tienen fila en `memory_search` o la tienen con un texto antiguo, y las cuenta en el informe (`search_index_repaired`). Esas memorias se guardaron, pero `mem search` no las encontraba o las encontraba por lo que decían antes. Si falla la escritura en el índice, la memoria se guarda de todos modos. `mem doctor --json` indica cuántas memorias están desfasadas o faltan en el índice, y `mem doctor --fix` puede reindexarlas.
- **TUI interactiva**: También accesible desde la TUI (tecla `m` → Opción 4: *Optimizar (grafos, relaciones e índices)*).

### Desinstalación completa

```bash
mem uninstall                                   # consola guiada: alcance, memoria, confirmación
mem uninstall ~/proyectos/mi-app --yes          # solo ese proyecto, sin preguntas
mem uninstall --all --yes --export ~/respaldo   # todo el sistema, exportando antes la memoria
mem uninstall --all --dry-run                   # muestra el inventario sin tocar nada
```

`--all` solo borra binarios dentro de `HOME`. Un binario fuera, como `/usr/local/bin/mem`, se
conserva y la salida indica que debes borrarlo a mano. Tampoco sigue enlaces fuera de `HOME`. Esta garantía
no protege frente a un proceso del mismo usuario que altere esos directorios durante la ejecución.

Con una terminal interactiva, `mem uninstall` pregunta el **alcance** (solo este
proyecto o todo gomemory del sistema), muestra un **inventario** de lo que existe
realmente (binario, memoria con su tamaño, configuración de agentes y archivos de
proyectos), pregunta qué hacer con la **memoria** (exportar antes de borrar,
recomendado; borrar sin exportar; o conservar) y pide confirmación. En el alcance
de sistema hay que escribir `gomemory`. Al terminar, un resumen marca cada
elemento con ✓ o ⚠; un ⚠ indica la ruta y cómo completarlo a mano, y no detiene
los demás pasos.

- **Solo el proyecto**: retira la integración (bloques de protocolo, entradas MCP,
  hooks, permisos, envoltorios), `.memory/`, una copia local `mem` de gomemory y
  **la memoria de ese proyecto en el almacén global**. La configuración global
  compartida por otros proyectos (por ejemplo `~/.codex/config.toml`) se conserva.
- **Todo el sistema** (`--all`): además retira la configuración de gomemory en tus
  agentes (`~/.claude.json`, `~/.claude/settings.json`, `~/.config/opencode/`,
  `~/.codex/config.toml` y sus respaldos, habilidades, incluidas las de HCD, y
  comandos), el almacén
  global completo y el binario. En los archivos que comparten otras herramientas
  solo se quitan las entradas de gomemory. Encuentra los proyectos por el
  registro que guarda `mem install` y, para instalaciones anteriores, buscando en
  tu directorio personal hasta 6 niveles (`--scan <dir>` cambia la raíz,
  `--no-scan` usa solo los registrados). En Windows, el binario que ejecuta la
  desinstalación no puede borrarse mientras corre: se aparta a la carpeta
  temporal (así su ubicación queda libre en el acto) y se borra unos segundos
  después de que termina el proceso.

La **exportación** va por defecto a `~/gomemory-export-AAAAMMDD-HHMMSS/`: un
archivo por proyecto, con el formato de `mem export`, más `index.json`, todo con
permisos privados (0700/0600). Cada archivo se reimporta con `mem import`. Si la
exportación falla, la memoria de ese proyecto no se borra.

Sin terminal interactiva hace falta `--yes`; sin él no se borra nada y el comando
termina con código 1. Códigos de salida: 0 (todo ✓), 1 (rechazado), 2 (uso
inválido, por ejemplo `--keep-memory` con `--export`), 3 (terminó con algún ⚠).

Ver también [contracts/cli-tui-contracts.md](../specs/003-memory-maintenance/contracts/cli-tui-contracts.md)
para el detalle completo de flags y comportamiento.

## 9. Grafo de Código (`mem index`)

```bash
mem index                 # Indexa el código Go propio (símbolos: archivos, paquetes, funciones, métodos, tipos, llamadas)
mem index --force          # Reindexado completo, ignora el cache incremental
mem index --skip-graph     # Solo el grafo propio; no reindexa proveedores externos
```

`mem index` construye el grafo de símbolos **propio** de gomemory (Go puro, vía
`go/parser`, sin dependencias externas), que alimentan las tools MCP
`search_code`/`get_symbol`/`list_dependencies`/`graph_status`. Tras el indexado
nativo, reindexa el proveedor **externo** de grafo de código ([CodeGraph](https://github.com/colbymchenry/codegraph),
multi-lenguaje) si está instalado, salvo que se pase `--skip-graph`. Si no está
instalado o falla, informa el resultado y continúa; el exit code permanece `0`
(el indexado nativo ya tuvo éxito).

Desde la v2.70.0 (HCD-096), `search_code` y `get_symbol` consultan primero
CodeGraph si está disponible e inicializado:

- `get_symbol` devuelve firma, ubicación, llamadores y llamados, incluidas las
  llamadas a métodos y un salto por interfaz (marcado «vía interfaz», hasta 20
  líneas). Acepta `Nombre` o `Tipo.Método` y, con `include_body: true`, añade el
  cuerpo numerado sin compresión.
- `search_code` busca en todos los lenguajes que indexa CodeGraph.
- Cada llamada a la CLI de CodeGraph tiene un plazo de 3 s y solo usa `status`,
  `sync`, `query`, `callers`, `callees` y `node`. Si hay cambios pendientes,
  sincroniza antes; si el plazo vence, la respuesta avisa de que las relaciones
  pueden estar desfasadas.
- Sin CodeGraph, sin `.codegraph/` o ante un fallo, ambas responden desde el
  índice propio y lo indican. El índice propio no resuelve llamadas a métodos:
  `get_symbol` y `list_dependencies` lo avisan en lugar de mostrar cero
  llamadores. Desde estas tools, la inicialización de CodeGraph solo se dispara
  en la raíz de un repositorio Git que no sea la raíz del sistema, el HOME ni un
  directorio temporal.

El indexado es incremental: solo vuelve a leer los archivos cuyo contenido
cambió. Desde la v2.49.2, una llamada a una función que todavía no existe queda
guardada como pendiente (tabla `code_pending_calls`). Cuando la función aparece
en otro archivo, la llamada se resuelve en ese mismo indexado, aunque el archivo
que llama no haya cambiado. Antes había que esperar a que ese archivo cambiara
o ejecutar `mem index --force`. Las bases creadas con versiones anteriores no
tienen esas pendientes, así que después de actualizar conviene ejecutar
`mem index --force` una vez en cada proyecto.

En la TUI, Configuración muestra por separado el estado de cada proveedor
externo configurado. La acción "Reindexar grafos externos" procesa todos los
proveedores configurados, informa el resultado de cada uno y continúa aunque
uno falle. Corre en segundo plano y evita disparos concurrentes.
La lista de proveedores se carga al iniciar la TUI; si cambias `code_graph_providers`
o actualizas el binario con la TUI abierta, ciérrala y vuelve a ejecutarla.

**Proveedor externo (opcional, "brazo extensor"):** si hay un binario CLI de
grafo de código externo instalado, gomemory lo usa para enriquecer `mem
context` (sección "Grafo de código externo": totales y lenguajes del índice) y
`mem pack build` (§10) con el mismo resumen, todo opcional, con degradación
silenciosa si no hay proveedor. Ajustes relevantes (`mem settings` o
`.memory/settings.json`):

| Ajuste | Default | Qué hace |
| :--- | :--- | :--- |
| `code_graph_disabled` | `false` | Desactiva CodeGraph como proveedor externo |
| `code_graph_providers` | *(ninguno: autodetección)* | Lista de comandos de proveedor (`codegraph`). Vacía, autodetecta `codegraph` en el PATH; los comandos heredados ajenos a CodeGraph se ignoran sin error |

Los ajustes `adr_sync_enabled` y `code_impact_annotation_disabled` se retiraron
en HCD-069: CodeGraph no expone ADR ni hotspots. Un `settings.json` que aún los
tenga sigue cargando, y la tabla `adr_sync_records` se conserva huérfana para
no cambiar el esquema.

Con `code_graph_providers` vacío, gomemory detecta `codegraph` en el PATH en
cualquier proyecto y máquina. Si el proyecto aún no tiene `.codegraph/`, el
refresco en segundo plano (`mem code-refresh`) lo inicializa automáticamente con
`codegraph init --yes`; si tiene cambios pendientes ejecuta `codegraph sync`, y
si necesita reconstrucción ejecuta `codegraph index --quiet`.

En cada proyecto también puedes ejecutar `mem index` para crear o reconstruir el
índice de CodeGraph y comprobarlo con `codegraph status`. Con CodeGraph activo,
`mem install` (y `mem update`) conecta su servidor MCP a los agentes presentes
(Claude, Codex, OpenCode y Antigravity) con
`codegraph install --target <faltantes> --location global --yes`, sin usar
`--target auto` (que crearía `~/.gemini/GEMINI.md`). `mem doctor` muestra en qué
agentes está conectado. CodeGraph aporta totales de nodos y relaciones, acceso a
`codegraph_explore` y `codegraph affected`. El directorio local `.codegraph/` se
ignora en este repositorio.

CodeGraph es el único proveedor externo. Si un `.memory/settings.json` antiguo
nombra otro en `code_graph_providers` o `code_graph_command`, gomemory lo
descarta al leerlo; con la lista vacía, detecta `codegraph` en el `PATH`.
`mem doctor` reconoce que CodeGraph está enganchado en Claude Code por su hook
`codegraph prompt-hook` en `~/.claude/settings.json`.

## 10. Optimización de Contexto (mem pack)

`mem context` te da todo el historial del proyecto. `mem pack` te da solo lo
que hace falta para una tarea concreta, sin pasarte de un presupuesto de
tokens explícito. Son dos herramientas distintas para dos preguntas
distintas: "¿qué pasó en este proyecto?" vs. "¿qué necesito saber para hacer
X, en no más de N tokens?".

```bash
# Armar un paquete de contexto para una tarea, con presupuesto de 4000 tokens
mem pack build --task "arreglar el bug de login" --max-tokens 4000

# Guardarlo como JSON para reusarlo (pack show/stats lo leen de ahí)
mem pack build --task "arreglar el bug de login" --max-tokens 4000 --json > paquete.json
mem pack show  < paquete.json     # re-renderiza el paquete en Markdown
mem pack stats < paquete.json     # solo el resumen de reducción (tokens antes/después)

# Comprimir un texto suelto (sin buscar memorias ni aplicar presupuesto)
mem pack compress < notas.txt
```

Qué hace `mem pack build`: busca memorias relevantes a la tarea, descarta las
que son casi duplicadas de otra ya incluida, comprime lo que no es crítico
(sin tocar código, URLs, rutas ni mensajes de error) y arma el paquete final
sin exceder `--max-tokens`. Si lo que es realmente crítico para la tarea ya
excede ese presupuesto por sí solo, el comando falla con un error explícito
en vez de devolverte un paquete incompleto sin avisar; así nunca crees que
tienes todo el contexto crítico cuando en realidad falta parte.

Cuánto suele ahorrar (medido el 2026-10-06; repítelo con
`mem pack build --json --task "…" --max-tokens 4000`): entre ~15% y ~40%
según la tarea, por descarte de duplicados y ajuste al presupuesto; con grafo
de código externo activo suma unos +5 puntos (medido 20.8% con grafo frente a
15.6% sin él). El grueso del ahorro no viene del compresor sino de traer solo
lo relevante (ver `mem pack savings` (§19) para el ahorro del motor y
`mem usage` (§16) para el ahorro por emisión).

Flags de `pack build`:

| Flag | Qué hace | Obligatorio |
|---|---|---|
| `--task` | Descripción de la tarea | Sí |
| `--max-tokens` | Presupuesto total de tokens | Sí |
| `--project` | Proyecto objetivo (default: el actual) | No |
| `--min-relevance` | Relevancia mínima 0–1 para incluir un candidato | No |
| `--max-items` | Tope de candidatos antes de rankear | No |
| `--no-compress` | Desactiva la compresión del contenido no crítico | No |
| `--no-speckit` | No incluye artefactos de Spec Kit de la feature activa | No |
| `--no-code-graph` | Desactiva la señal del grafo de código externo | No |
| `--json` | Emite el paquete completo en JSON, en vez de Markdown | No |
| `--receipt` | Añade el recibo de procedencia (fuentes, huellas, seleccionado u omitido y por qué, refs recuperables) y la contabilidad ampliada; también cuentan en el presupuesto | No |

El presupuesto se mide sobre la respuesta completa que se imprime (Markdown o JSON), no solo sobre el contenido de los items. Si el contenido crítico no cabe, el comando termina con un error explícito en vez de recortarlo, y una consulta sin coincidencias lo declara («Sin coincidencias para la consulta») en lugar de rellenar el paquete con candidatos irrelevantes.

Disponible también vía MCP (`pack_build`, `pack_show`, `pack_stats`,
`pack_compress`) para que el agente lo pida él mismo dentro de la
conversación, sin pasar por la terminal. La tool `pack_build` expone el
mismo apagador como `no_code_graph` (booleano, no `include_code_graph`; el
default siempre es "activado" salvo que el cliente lo desactive explícito).

Si CodeGraph está disponible como proveedor externo, `mem pack build` también lo
consulta con el mismo criterio de snapshot cacheado y degradación silenciosa que
usa `mem context`: si sobra presupuesto puede incluir un ítem compacto de
arquitectura. Sin proveedor configurado, o con `--no-code-graph`/`no_code_graph`,
el comportamiento es exactamente el de antes de esta señal.

> `.memory/settings.json` ya reserva claves para esta feature
> (`context_default_budget`, `context_min_relevance`, `context_max_items`,
> `context_dedup_disabled`), pero hoy la CLI y el MCP no las leen:
> `--task`/`--max-tokens` son siempre explícitos por invocación. Editarlas a
> mano en el JSON no cambia el comportamiento todavía. La excepción es
> `context_compression_disabled`: sí se lee, como valor heredado, y con
> `context_compression_level` sin fijar equivale a `none` (ver §19).

## Referencia Rápida

```bash
# Instalación
mem setup opencode              # Plugin para OpenCode
mem setup claude-code           # Plugin para Claude Code

# Configuración
mem settings --show                       # Ver settings (auto-approve, grafo externo, etc.)
mem settings --code-graph=false           # Apagar el grafo de código externo
mem settings --code-graph-providers=a,b   # Proveedores candidatos, en orden de prioridad
mem settings --protected-branches=a,b     # Ramas protegidas de HCD (vacío = main, master, develop)

# Portabilidad de memorias
mem export                          # Volcar memorias + relaciones a un JSON portable
mem import backup.json              # Importarlas en otro proyecto/máquina (dedup)

# Optimización de contexto
mem pack build --task "..." --max-tokens 4000   # Paquete de contexto acotado a una tarea
mem pack compress < texto.txt                   # Comprimir un texto suelto

# Socratica
mem socratica refine "texto"    # Refinar un prompt (hasta 3 preguntas, aprobación explícita)
mem socratica pending           # Flujos pendientes por agente

# Mantenimiento de memoria
mem purge --older-than-days 90  # Purgar memorias viejas del proyecto actual
mem compact                     # Recuperar espacio en disco
mem optimize                    # Saneamiento de grafos, relaciones e índices FTS5/SQLite
mem gc                          # Garbage collection a demanda (90 días default)
mem uninstall --yes             # Desinstala este proyecto (--all: todo el sistema)

# Verificación
mem --help                      # Listar comandos
mem context                     # Contexto del proyecto (markdown)
go test ./...                     # Tests
```

Para más detalles técnicos, ver:
- `docs/MEMORY-PROTOCOL.md`: referencia técnica del protocolo

---

## 11. Registro Multi-Agente (detalle completo)

Dos formas de configurar agentes, según si soportan registro MCP a nivel de usuario:

**Global (una vez por máquina)**: `mem setup-mcp --scope global`. Sin `--agents` incluye OpenCode, Claude Code, Codex y Antigravity CLI (este último solo si está instalado):

| Agente | Config MCP | Notas |
|--------|-----------|-------|
| **Claude Code** | `~/.claude.json` → `mcpServers.gomemory` (scope `user`) | Registrado vía `claude mcp add`, con detección de colisión de nombre |
| **Codex** | `~/.codex/config.toml` → `[mcp_servers.gomemory]` | Tabla única, sin `cwd` por proyecto |
| **Antigravity CLI** | `~/.gemini/config/mcp_config.json` → `mcpServers.gomemory` | Se incluye por defecto si `agy` está instalado; también con `--agents agy`. Escribe hooks en `hooks.json` y skills en `~/.gemini/config/skills`, y guarda antes una copia de cada archivo de configuración. No comprime salidas ni avisa tras compactar |
| **OpenCode** | `~/.config/opencode/opencode.json` → `mcp.gomemory` | OpenCode mergea la config de usuario con la del proyecto activo (confirmado con `opencode debug config`); el plugin se instala en el mismo paso |

**Por proyecto (`mem install`, o `mem setup-mcp --scope project`)**: necesario para Cursor (sin registro global conocido), opcional para Claude/Codex/OpenCode:

| Agente | Config MCP | ¿Lo configura `mem install`? | Hooks |
|--------|-----------|------------------------------|-------|
| **Claude Code** | `.mcp.json` | Sí | Ciclo de sesión, compactación, turnos, subagentes y modo plan |
| **OpenCode** | `opencode.json` | Sí | `plugin/opencode/gomemory.ts` (auto-inicio, ya es global) |
| **Cursor** | `.cursor/mcp.json` | Sí | — |
| **Codex** | `~/.codex/config.toml` | Sí | Ciclo de sesión y turnos; el registro efectivo es de usuario |
> Windsurf y Cline dejaron de estar soportados en v2.38. `mem uninstall` sigue
> retirando la entrada de gomemory de `.windsurf/mcp_config.json` y
> `.cline/mcp_settings.json` si una versión anterior la escribió.

> Los hooks son subcomandos del binario (`mem hook <evento>`), no scripts shell:
> no dependen de `bash`/`curl` ni de un servidor HTTP, y corren igual en Windows.
>
> Un hook nunca aborta el arranque del agente: ante cualquier
> error sale silencioso con código 0.
>
> El protocolo de memoria (cuándo guardar, buscar, cerrar sesión) no depende de
> ningún archivo del repositorio: el servidor `mem mcp` lo declara en
> `initialize.instructions`, en la descripción de cada tool, y embebido en la
> respuesta de `get_context`. `mem install` ya **no** escribe el
> bloque en `AGENTS.md`/`CLAUDE.md`, que era una segunda copia del mismo texto.

### Configuración Manual MCP

Si prefieres no usar el instalador: con `mem` en el PATH, `claude mcp add -s user gomemory mem mcp` registra el
mismo resultado que `mem setup-mcp --scope global --agents claude` (delegar
en el CLI de Claude Code es más seguro que editar `~/.claude.json` a mano:
es un archivo grande con formato propio). Si prefieres editarlo directamente,
la entrada global vive en `~/.claude.json` → `mcpServers.gomemory`:

```json
{
  "mcpServers": {
    "gomemory": {
      "command": "/ruta/a/mem",
      "args": ["mcp"]
    }
  }
}
```

Para scope de proyecto en vez de global, la misma entrada va en `.mcp.json`
en la raíz del repo. Reiniciar el agente. Verificar con `/mcp`: gomemory expone
33 tools base y cuatro adicionales cuando Octopus AAR está activado (37).

> Nota: si existen **ambos** (un `.mcp.json` de proyecto y una entrada global
> con la misma clave `gomemory`), el de proyecto tiene precedencia (confirmado
> empíricamente). Si registraste el scope global y no ves el cambio, revisa que
> el repo actual no tenga su propio `.mcp.json` residual.

---

## 12. Seguridad

- Sin telemetría externa: los registros de uso y enrutamiento permanecen en el almacén local.
- Binario autocontenido, sin dependencias compartidas que puedan ser comprometidas.
- Redacción automática: el contenido envuelto en `<private>...</private>` (también anidado o sin cierre) y las credenciales reconocidas se eliminan antes de llegar a la base de datos, en memorias, resúmenes de sesión, razonamientos de relaciones, diagnósticos y el ledger de revisión, y no se reemiten en consultas, contexto ni exportaciones. Los registros anteriores se sanean con `mem sanitize`.
- SQLite en modo WAL: integridad ACID con Write-Ahead Logging. Los datos sobreviven cortes de energía.
- Permisos MCP granulares: `forget_memory` queda fuera de auto-approve por ser destructivo/irreversible.
- Sin escrituras ni borrados fuera del proyecto: `install`, `update`, `setup-mcp` y `uninstall` no siguen enlaces simbólicos en la configuración del proyecto (`.claude/`, `.mcp.json`, `opencode.json`, los MCP de Cursor, Windsurf y Cline, archivos de instrucciones, `.gitignore`, `.specify/`, plugins y envoltorios). Si uno es un enlace, el paso se omite con un aviso, porque seguirlo modificaría o borraría un archivo fuera del repositorio. En el ámbito de usuario (`~/.claude`, `~/.config/opencode`) el enlace sí se sigue y se conserva: un enlace desde un repositorio de dotfiles es la configuración elegida.
- Permisos conservados: al reescribir un archivo de configuración se mantiene su modo; un `settings.json` con `0600` no pasa a ser legible por otros usuarios.

---

## 13. Stack Técnico

| Componente | Tecnología |
|------------|------------|
| Lenguaje | Go 1.27+ |
| Base de datos | SQLite embebido (`modernc.org/sqlite`, sin CGO) |
| TUI | `charmbracelet/bubbletea` + `bubbles` + `lipgloss` |
| MCP SDK | `github.com/modelcontextprotocol/go-sdk` |
| Timestamps | UTC-5 (Bogotá/Colombia, sin DST) |
| Dependencias runtime | 0 — binario autocontenido (~16MB) |
| Portabilidad | Linux, macOS, Windows (cross-compile nativo) |

---

## 14. Portabilidad

```bash
# Cross-compile sin toolchain adicional
GOOS=darwin  GOARCH=arm64 go build -o mem-darwin-arm64 ./infrastructure/
GOOS=darwin  GOARCH=amd64 go build -o mem-darwin-amd64 ./infrastructure/
GOOS=linux   GOARCH=amd64 go build -o mem-linux-amd64 ./infrastructure/
GOOS=windows GOARCH=amd64 go build -o mem-windows-amd64.exe ./infrastructure/
```

- El almacén SQLite global usa WAL; para mover memoria entre máquinas usa
  `mem export` y `mem import`, no copies una base activa.
- Timestamps UTC-5 independientes de la zona horaria local
- Las configuraciones MCP invocan `mem` desde el PATH; vuelve a ejecutar
  `mem setup-mcp` si cambia su ubicación o la integración queda desactualizada.
- Desde v2.65.0, `.memory/settings.json` aguanta que lo guarden binarios de
  versiones distintas (por ejemplo, el `mem` global y una copia local del
  proyecto). `mem` solo escribe las claves que cambió el comando y deja el resto
  como estaba, incluidas las claves que no conoce. Si el archivo no se puede
  leer entero, `mem` no escribe y muestra un error con la ruta para que lo
  corrijas. La escritura usa un temporal que se renombra al final, así que un
  fallo a mitad deja el archivo anterior.
- Cada skill que gomemory instala en `~/.claude/skills`, `~/.codex/skills`,
  `~/.config/opencode/skills` o `~/.gemini/config/skills` lleva al lado un
  `.gomemory-skill.json` con `schema`, `skill`, `mem_version` y el `sha256` de
  su `SKILL.md`. Con él, pi-gomemory sabe si una copia es la que escribió `mem`
  y de qué versión; si editas una `SKILL.md`, el hash deja de coincidir y la
  copia cuenta como tuya. `mem setup-mcp --scope global` repone la marca si
  falta. No la edites a mano.

---

## 15. Modo Plan Determinista (`mem doctor`)

Entrar en modo plan tiene una garantía **determinista**, no solo un texto de
protocolo que el agente puede o no seguir: si el agente presenta un plan para una solicitud no
trivial y ese plan no tiene forma de árbol de tareas atómicas, el sistema lo **devuelve** con el
motivo antes de que llegue a la persona.

### El guard de forma del plan

```bash
mem hook plan-guard        # invocado por el agente antes de presentar el plan
```

- Una sola devolución por episodio de plan; nunca bloquea dos veces.
- Nunca se activa sobre solicitudes triviales de un solo paso.
- Apagable desde la configuración: `plan_guard_disabled` en `.memory/settings.json`, o el
  interruptor "Exigencia de forma del plan" en la TUI (`mem` → Configuración).
- Sesgado a permitir: ante cualquier duda, deja pasar el plan.

Ver [`docs/AGENT-INTEGRATION.md`](./AGENT-INTEGRATION.md) para el contrato completo (los tres
niveles de garantía y los cuatro dialectos de salida: `neutral`, `json`, `claude` y `text`), pensado
para que cualquier agente, incluso uno que gomemory no conozca, pueda implementarlo.

### `mem doctor` — reporte de cobertura

```bash
mem doctor                 # reporte legible
mem doctor --json          # salida estable, para scripts
mem doctor --strict        # sale con código 1 si detecta problemas (uso en CI)
```

Recorre, por agente y por ámbito (proyecto/usuario), los canales del modo plan atómico (guard de
forma, contexto al entrar, recordatorio por turno, instrucciones) y los del brazo extensor de grafo
de código (de solo lectura: `mem doctor` nunca lo escribe ni lo corrige). Reporta cada canal como
`ok`, `outdated`, `duplicated`, `missing` o `not_applicable` (agente no instalado, o no soporta ese
tipo de canal; nunca se usa para ocultar un canal roto). Un canal `not_applicable` con motivo es una
**degradación declarada**, no un problema; `outdated`, `duplicated` y `missing` sí cuentan para
`--strict`.

El diagnóstico también comprueba el índice de búsqueda. Si la comprobación falla,
`--json` deja la causa en `search_index.error`, suma un problema en `problems` y
`--strict` sale con código `1`.

En ámbito proyecto, un hook de Claude que ya registra `~/.claude/settings.json` cuenta como
cubierto: `mem install .` no lo repite en el proyecto para que cada evento no corra dos veces.

### `mem doctor --fix` — reparar y volver a diagnosticar

```bash
mem doctor --fix --dry-run   # muestra el plan sin ejecutar nada
mem doctor --fix             # pide confirmación y aplica
mem doctor --fix --yes       # aplica todo sin preguntar
```

Ejecuta las correcciones que el informe ya propone, solo para lo que gestiona gomemory:

| Problema | Acción | Ámbito |
| :--- | :--- | :--- |
| Canal de gomemory roto en el proyecto | `mem install . --yes` | proyecto |
| Canal de gomemory roto en el usuario | `mem setup-mcp --scope global --agents <agente>` | máquina |
| Plugin de OpenCode que no carga, o `gomemory.test.mjs` sobrante | `mem setup-mcp --scope global --agents opencode` | máquina |
| Hooks de Claude repetidos en usuario y proyecto | retira del proyecto los que ya cubre el global | proyecto |
| Almacén de originales al 90 % | `mem pack purge` | proyecto |
| Memorias fuera del índice de búsqueda o desfasadas (HCD-087) | reindexar las memorias afectadas | proyecto |
| Servidor MCP de CodeGraph sin conectar | `codegraph install --target … --location global --yes` | máquina |

Algunos problemas no tienen corrección automática y el informe los lista aparte, bajo «Sin
corrección automática». Por ejemplo, un agy en una versión cuyo contrato de hooks nadie ha
comprobado (las series comprobadas son la 1.4, la 1.5 desde la v2.71.0 y la 1.6 desde la v2.74.5): reinstalar no cambia la versión, así que `--fix` no propone nada y `--json` no da
`remedio` para ese canal (HCD-088). El canal sigue contando como problema.

Si falla la comprobación del índice de búsqueda, `--fix` informa del fallo sin
intentar reindexar. Revisa la causa y vuelve a ejecutar el diagnóstico.

Las acciones de proyecto se confirman juntas. Cada acción de ámbito máquina se confirma por
separado y muestra que afecta a todos los proyectos. Después se repite el diagnóstico y se
resume `problemas antes → después`; con `--strict`, el código de salida usa el estado final.
Una reparación puede habilitar otra (CodeGraph solo se propone cuando ya existe la configuración
del agente); si quedan acciones pendientes, vuelve a ejecutar `mem doctor --fix`.

Nunca toca los canales del brazo de grafo de código, los plugins ajenos de OpenCode ni el binario
(`mem update`). Con `--json` sin `--yes` solo simula; la clave `fixes` lista cada acción con su
`resultado` (`aplicada`, `fallida`, `omitida` o `simulada`), `problemas_antes`,
`problemas_despues` y `pendientes`. Nada se repara fuera de `mem doctor --fix`.

### Habilitar una sola vez para todos los proyectos

```bash
mem setup-mcp --scope global --agents claude,codex,opencode
```

El ámbito global también registra los hooks del modo plan. Un proyecto nuevo,
sin instalación propia, queda cubierto por la configuración del usuario.

### Export / Import de memorias (portable, cross-OS)

Cuando no quieres copiar la base entera sino **mover el conocimiento de un
proyecto a otro** (o entre máquinas con distinto S.O.), usa el bundle JSON:

```bash
# En el proyecto origen: vuelca memorias + relaciones a un JSON autocontenido
mem export                                   # gomemory-export-<proyecto>-<YYYYMMDD>.json
mem export --out backup.json                 # ruta explícita

# En el proyecto destino: impórtalo (append con dedup, no duplica)
mem import backup.json
```

- **Contenido:** todas las memorias **+ sus relaciones** (sinapsis y veredictos
  del juez), preservando el grafo. El formato es JSON UTF-8, sin ids acoplados a
  la base (se remapean por `ref_id`) ni rutas absolutas de máquina.
- **Import idempotente:** dedup por hash de `tipo+título+contenido`; reimportar
  el mismo archivo no crea duplicados. Preserva los `created_at/updated_at`
  originales, remapea el proyecto y los ids de relación, y **no** genera
  sinapsis automáticas espurias.
- **Privacidad:** el export aplica `ProtectText` a títulos, contenidos, prompts
  de origen y razonamientos: una fila guardada antes de la protección vigente
  no se reemite en crudo en el bundle. Los originales comprimidos con contenido
  protegido no se exportan como recuperables.
- **También desde la TUI:** tecla `c` → *Configuración* → *Exportar memorias* /
  *Importar memorias*. Esa misma pantalla muestra el estado del grafo de código
  externo y permite alternar el toggle sin salir a la línea de comandos.

## 16. Benchmark de tokens (`mem usage`)

`mem usage` responde, con datos medidos y no con intuición, cuánto ahorra `gomemory` al emitir
contexto en la sesión actual.

```bash
mem usage                    # sesión activa (o la más reciente con registros, o vacío)
mem usage --session <id>     # una sesión concreta
mem usage --all              # acumulado de todas las sesiones del proyecto
mem usage --json             # forma legible por máquina; es el contrato que manda
```

Cada llamada que emite contexto (`mem context`, `search_memories`, `list_memories`, `mem pack
build/compress`, y cualquier otra operación por cualquier canal) queda registrada con la línea base
(lo que habría costado sin optimizar) y lo efectivamente emitido. El reporte muestra llamadas,
línea base, emitido, ahorro absoluto y porcentaje de reducción, con desglose por operación y por
canal (`mcp`, `cli`, `tui`).

**Dos ahorros distintos, no los mezcles:** `mem usage` mide el ahorro por
**emisión** (dedup, presupuesto, modo índice: ~84% en la sesión medida el
2026-10-06, 432099 → 67495 tokens); `mem pack savings` (§19) mide el ahorro
por **compresor** (alto en json/table/listing, ~0.3% en structural/prose, que
degrada intacto por diseño).

**Qué no mide `mem usage`:** solo cubre el contexto que entrega gomemory
(memoria, plan, búsquedas) frente a entregarlo completo. No incluye las
salidas de herramientas ni el resto de la conversación, que suelen dominar el
consumo de una sesión, así que su porcentaje no es el ahorro de la sesión. El
reporte lo dice en su cabecera desde la v2.36.3. Para la compresión de
salidas, consulta `mem pack savings`.

**Honestidad de la medición:** la cabecera del reporte declara que el conteo es una aproximación
neutral (~4 caracteres por token), no el tokenizador de ningún proveedor; las cifras son
comparables contra sí mismas, no contra la facturación de nadie. Por defecto, todo lo que se
muestra está **medido**. Si se configura una ventana de referencia (`usage_window_tokens` en
`.memory/settings.json`, `0` = sin ventana por defecto), aparece una línea adicional rotulada
explícitamente `(estimado)` con el ahorro como porcentaje de esa ventana.

Contrato completo de la salida `--json`: [`docs/USAGE-REPORT-CONTRACT.md`](./USAGE-REPORT-CONTRACT.md).

**También desde la TUI:** tecla `u` desde la lista principal. La pantalla tiene dos secciones: la
[1] muestra el mismo reporte que `mem usage` para la sesión activa; la [2] deja escribir una tarea
y un presupuesto y calcular un snapshot puntual de optimización de contexto (motor compartido con
`mem pack build`), que no se conserva entre visitas a la pantalla.

### Consolidar memorias redundantes (`mem consolidate`)

```bash
mem consolidate            # previsualiza qué se fundiría (nada se modifica)
mem consolidate --apply    # aplica de verdad
```

Funde en una sola fila los grupos de memorias redundantes de un proyecto (por clave de tópico
compartida y por registros automáticos de actividad con contenido idéntico) sin perder ningún
contenido (los textos distintos de un grupo se conservan fusionados en la fila que queda). Es
irreversible: por eso previsualiza por defecto. También disponible en la TUI: pantalla de
*Mantenimiento* → *Consolidar*.

### Detalle de una memoria por ID (`mem get`)

```bash
mem get <id>
```

Recupera el detalle completo de una memoria por su identificador, con el mismo mecanismo de
drill-down que la tool MCP `get_memory`, disponible también desde la línea de comandos.

## 17. Revisión adversarial por consenso (`mem review`)

Dos revisores independientes analizan el mismo target congelado, y un defecto
solo se considera real cuando ambos lo encuentran por separado. Sirve para
validación de alta confianza sobre algo concreto: un diff, un commit, una
especificación, una migración, un contrato.

La diferencia con pedirle a un agente que "revise bien" es que aquí las reglas
no se piden, se imponen. gomemory rechaza corregir un hallazgo sin corroborar,
exceder el presupuesto de rondas, o declarar un veredicto por parámetro. El
agente propone; gomemory valida y persiste.

### Abrir una revisión

```bash
mem review --pending          # TODO el trabajo pendiente (recomendado)
mem review --diff             # solo cambios que git diff ve
mem review --commit HEAD      # un commit concreto
mem review --file specs/042/spec.md

mem review --pending --read-only   # revisión que valida pero no corrige
```

Imprime el `review_id`, el digest congelado del target, el nivel de
independencia alcanzado y la **política efectiva** con la que quedó congelada la
revisión. Si ambos revisores usan el mismo proveedor y modelo, el nivel es
`degraded`: se declara así en vez de presentarse como una revisión plenamente
independiente que no lo fue.

**`--pending` frente a `--diff`.** `--diff` usa `git diff`, que no ve los archivos
sin seguimiento: una revisión de trabajo en curso con archivos recién creados
congelaba un target que no los contenía, y los revisores inspeccionaban menos de lo
que se creía. `--pending` incluye cambios preparados, sin preparar y archivos nuevos
no ignorados, con una identidad reproducible. Sobre un árbol limpio falla con
diagnóstico en vez de congelar un target vacío.

**`--read-only`.** Declara una revisión que valida pero no corrige. Con un defecto
grave confirmado termina `ESCALATED` en una sola llamada, en vez de quedarse
esperando una corrección que su alcance prohíbe. Sin esta distinción, una revisión de
solo validación se quedaba bloqueada para siempre.

### Revisión de seguimiento (`--since`)

Después de corregir, lo normal es volver a revisar. Sin enlace, cada revisión
empieza de cero: los revisores releen todo el alcance y vuelven a encontrar lo
que ya estaba cerrado. Con `--since` la revisión nueva parte de la anterior:

```bash
mem review --commit HEAD --since acr_7c2afcf0-...
```

La revisión anterior tiene que estar terminada. La nueva hereda lo que dejó
asentado y calcula con git qué archivos cambiaron entre los dos commits. Ese
delta es lo único que los revisores tienen que leer. Si un revisor vuelve a
encontrar un hallazgo heredado, lo cita con `settled_ref`: si su archivo no
cambió, el motor no lo vuelve a adjudicar; si cambió, lo reabre.

La salida incluye una línea «ahorro estimado» (en MCP, el bloque `savings`):
los tokens del alcance completo frente a los del delta, menos lo que ocupa la
lista de heredados. Es una estimación de lo que el revisor deja de leer, no
del consumo real del modelo. Si el objetivo no es un commit, no hay delta de
git y la línea dice «no medible» con el motivo.

### Política del proyecto

```jsonc
// .memory/settings.json
{
  "review_max_fix_rounds": 2,
  "review_auto_fix_severities": ["CRITICAL", "HIGH"],
  "review_fix_authorized": true
}
```

La política se congela en la revisión al iniciarla: cambiarla después no altera
revisiones ya abiertas. Un valor explícito en `review_start` gana a la del proyecto,
y esta a los defectos.

### Consultar

```bash
mem review status                 # la revisión abierta, si la hay
mem review status <review-id>
mem review history [--limit N]
mem review show <review-id>       # linaje completo
```

`status` de una revisión en curso muestra su **etapa**, no un veredicto:
confundir "va por la mitad" con "terminó sin defectos" es el error que esta
funcionalidad existe para impedir. Muestra además el alcance (solo lectura o
autorizada a corregir) y los recuentos por clasificación, severidad y estado de
re-juicio.

`show` reconstruye el linaje completo sin abrir la base: para cada hallazgo, sus
hallazgos fuente, la ronda de corrección que lo abordó, lo que declaró **cada**
revisor al revalidarlo y el estado agregado resultante.

### Qué garantiza el protocolo

- La clasificación de consenso debe cubrir **todos** los hallazgos de la ronda,
  exactamente una vez. Omitir uno rechaza la clasificación entera.
- La severidad de una clasificación se **deriva** de sus fuentes: no hay forma de
  degradar un `HIGH` corroborado.
- Un hallazgo queda `RESOLVED` solo si la corrección vigente lo incluye y **los dos**
  revisores lo dan por resuelto por separado. Un `REGRESSED` de cualquiera manda.
- Cada corrección parte del target que dejó la anterior. La cadena no admite saltos.
- `APPROVED`, `ESCALATED` e `INCOMPLETE` son inmutables: sobre ellos no se admite
  ningún resultado, consenso, corrección ni promoción.
- El aprendizaje solo se promueve desde una revisión aprobada.

### El ciclo

```text
target congelado → revisor A + revisor B (aislados) → consenso
   → CONFIRMED severo → corrección acotada → re-revisión
   → veredicto: APPROVED · ESCALATED · INCOMPLETE
```

- **CONFIRMED**: lo encontraron los dos por separado. Es lo único corregible
  automáticamente, y solo en severidad CRITICAL o HIGH por defecto.
- **SUSPECT**: lo vio uno solo. No dispara corrección.
- **ESCALATED**: hay algo severo sin resolver tras agotar las rondas, o una
  contradicción entre revisores. Lo decide una persona.
- **INCOMPLETE**: un revisor falló. Nunca se convierte en aprobado.

El presupuesto por defecto es de 2 rondas de corrección; configurable con
`review_max_fix_rounds` en `.memory/settings.json`, junto a
`review_auto_fix_severities`.

### Qué se conserva

Un defecto confirmado **y resuelto** puede promoverse a memoria del proyecto:
problema, causa raíz, resolución y verificación. No hay dónde poner un
transcript ni una cadena de razonamiento; la estructura no tiene ese campo.
Dos revisiones del mismo patrón refuerzan una memoria en vez de crear dos, y el
aprendizaje reaparece solo en `mem context` de sesiones futuras.

Una revisión aprobada **no** autoriza commit, push, merge, PR ni despliegue.

---

## 18. Octopus AAR

Octopus decide si una unidad de trabajo se mantiene inline o se delega. No inicia agentes: devuelve una ruta, un presupuesto y un contrato para que el runtime del agente ejecute el trabajo.

Está apagado por defecto. Actívalo desde Configuración en la TUI o con `octopus_enabled: true` en `.memory/settings.json`. Mientras está apagado, sus tools MCP no se registran y no se guarda telemetría.

```bash
# Decide la ruta de una tarea
mem octopus route "Investigar una carrera de expiración" --class investigation --read-only --files a.go,b.go

# Simula un plan JSON; no inicia subagentes
mem octopus plan --file plan.json

# Consulta límites, uso e historial
mem octopus status
mem octopus usage
mem octopus history -n 20
```

Las tools MCP disponibles al activar el módulo son `octopus_route_task`, `octopus_route_plan`, `octopus_report` y `octopus_status`.

Cómo mide Octopus la unidad antes de decidir:

- **Alcance.** El contexto se mide con el objetivo más el contenido de `files`. Las rutas relativas se resuelven contra la raíz del proyecto y los globs (`app/routes/*.py`) se expanden a sus archivos. Si el alcance no se puede leer, el contexto queda en el texto del objetivo, y por debajo de 500 tokens la unidad no se delega.
- **Trabajo duplicado.** Una unidad sale INLINE como «trabajo equivalente ya completado» cuando una memoria curada (no un checkpoint) reúne al menos el 80 % de los términos del objetivo dentro de un mismo pasaje de 64 tokens significativos. Las palabras sueltas repartidas por un documento largo, como la constitución, no cuentan.
- **Parámetros.** La regla de delegación que reciben los agentes lista las claves exactas de `octopus_route_task`: `objective` es obligatoria y el schema rechaza cualquier clave que no conozca.

---

## 19. Compresión nativa de contexto

GoMemory ofrece tres niveles de compresión:

- `none`: conserva el contenido sin compresión.
- `structural`: mantiene el comportamiento compatible con versiones anteriores.
- `max`: selecciona compresores deterministas para JSON, código, logs, diffs,
  tablas y prosa. El contenido omitido se conserva temporalmente y se identifica
  con marcas `⟦mem⟧ … ref=<ref>`. En `mem search`, la fila cuyo título es igual
  a la consulta (sin distinguir mayúsculas) nunca queda tras una marca, para que
  su ID siempre esté visible.

Configura el nivel y las opciones relacionadas con `mem settings`:

```bash
mem settings --compression-level=max
mem settings --tool-output-compression=true
mem settings --concise-output=true
mem settings --show
```

La TUI expone las mismas opciones en la pantalla **Configuración**. Después de
cambiar `--tool-output-compression`, ejecuta `mem install` para registrar o
retirar el hook del runtime. Claude Code y OpenCode lo admiten. Codex 0.166.0 solo cubre shell, y únicamente después de confiar el hook. Antigravity CLI no lo admite: `PostToolUse` no entrega la salida.
La salida de `codegraph_explore` nunca se comprime: es código fuente con número
de línea, listo para editar, y recortarlo obligaría a releer el archivo.

`get_context` y `get_plan_context` aceptan `full=true` para volver a recibir
todo el contenido aunque ya se haya enviado durante la sesión. Úsalo cuando
seas un subagente, la salida anterior se haya truncado o hayas perdido el
contexto tras una compactación. En CLI: `mem context --full` y
`mem plan-context --full`. Los marcadores `⟦ya entregado⟧` incluyen esta vía
de recuperación.

### Comprimir y recuperar contenido

```bash
mem pack compress salida.json --level max
mem pack compress salida.json --compare
mem pack compress salida.json --level max --json
mem pack retrieve <ref>
mem pack retrieve --project otro <ref>
```

`mem pack retrieve` escribe el original exacto en `stdout`. Una referencia
desconocida, caducada o guardada por otro proyecto produce el código de salida 2,
sin revelar su contenido; `--project` (MCP: `project`) recupera las refs de un
paquete construido para otro proyecto. Los originales caducan
por inactividad y están sujetos al límite de almacenamiento configurado. El
valor efectivo de `compression_originals_max_mb` tiene un mínimo de 8 MB, para
que el límite no expulse los originales de una misma llamada.

Las herramientas MCP equivalentes son `pack_compress`, `pack_retrieve` y
`pack_savings`. Cuando una salida incluye una marca, la línea de recuperación
indica cómo consultar el bloque omitido.

### Medición y ajuste

```bash
mem pack savings
mem pack savings --json
mem pack tune --reset
mem pack tune --reset --type code/go
mem pack purge
```

`savings` informa de usos, tokens antes y después, recuperaciones,
degradaciones y latencia. En documentos mixtos, las omisiones se atribuyen al
tipo de contenido de cada bloque. Las filas sin usos propios muestran `—` en
las métricas que no aplican. Si una categoría acumula al menos 20 omisiones y
su tasa de recuperación supera el umbral configurado, GoMemory reduce su
agresividad. El ajuste nunca aumenta automáticamente; `tune --reset` lo
restablece.

### Compresión de salidas de herramientas

La compresión de herramientas es opt-in y nunca reemplaza la salida si no hay
ganancia, si vence el presupuesto de 150 ms o si la forma no es compatible.
Excluye operaciones de lectura y edición, y todas las herramientas de
GoMemory. Los textos privados o que parecen contener credenciales no generan
referencias recuperables.

Desde la feature 035 la compresión de salidas **nunca altera lo que el agente
pidió**:

- No actúa por debajo de unos 2 000 tokens.
- Excluye las lecturas exactas y los diagnósticos: `get_code_snippet` y los
  comandos que empiezan por `sed`, `cat`, `head`, `tail`, `git diff`,
  `git show` o `mem doctor`.
- La prosa sale intacta, los arrays de hasta 50 elementos (resultados de
  búsqueda) llegan completos y nunca se colapsan espacios. El código Go se
  reconoce aunque sea un fragmento sin `package`.
- Los listados (`grep -rn`, `rg`, `find`) se resumen: 15 primeras y 5 últimas
  líneas literales, todas las líneas con error/FAIL/panic, y una marca con la
  ref del original y un conteo por archivo.
- Los logs conservan todas las líneas con error, `FAIL` o pánico, aunque no
  empiecen por ellas: en `gh run view --log` o `docker compose logs` cada
  línea lleva delante el job, el paso o el servicio. También se conserva el
  bloque que sigue a cada `--- FAIL` (las aserciones y el log del test, como
  `x_test.go:31: esperaba 1, obtuve 0`) hasta la siguiente frontera de
  `go test`, con un tope de 30 líneas por bloque. Un log de CI casi todo de
  fallos se comprime poco, porque casi todo es información que importa.
- La nota «Marcas ⟦mem⟧…» aparece una vez por conversación.
- `mem pack savings` separa «sin ganancia» (no hubo nada que ganar) de
  «degradaciones» (el motor tuvo que renunciar).

Compatibilidad verificada (medido el 2026-10-06 con salidas sintéticas grandes
y repetitivas; el hook solo reescribe con ganancia recuperable):

- Claude Code 2.1.282: salida sustituida mediante `PostToolUse` (JSON de 60
  elementos: ~20k caracteres → ~1k, resto recuperable por `ref`).
- OpenCode 1.x y 2.x: el hook **emite** la reescritura (verificado el mismo
  resultado que en Claude), pero la sustitución final depende del runtime:
  modo best-effort. `mem doctor` lo presenta como activo (best-effort), no
  como fallo.
- Codex 0.166.0 y 0.167.0: el hook shell (`PostToolUse` sobre `Bash`)
  sustituye las salidas largas por una referencia recuperable con
  `continue: false` y `stopReason`. Actúa solo si el host confía en el hook,
  si `tool_output_compression` está activo en `.memory/settings.json` y si la
  versión instalada figura en la lista verificada. No cubre salidas MCP
  ajenas, como `codegraph_explore`, ni el historial de la sesión. `mem doctor`
  informa del estado de cada condición. Las versiones posteriores no se dan
  por compatibles sin una sonda nueva ([sonda 0.167.0](evidence/hcd076/codex-0.167.0.md)).

El ajuste `codex_context_budget` de `.memory/settings.json` limita el arranque
de Codex. Se mide en caracteres y solo actúa en `mem hook session-start`
cuando el hook recibe `--agent codex`, forma que registra `mem setup-mcp` al
instalar. El tope efectivo es el menor entre el ajuste y el límite del canal
(10 000 caracteres). Para otros agentes, o sin el ajuste, la salida no cambia.
Con un presupuesto muy bajo el recorte deja sobre todo el aviso, así que
conviene medir el arranque real del proyecto antes de fijarlo
([mediciones](evidence/hcd076/after.md)).

El hook `user-prompt-submit` de Codex también se registra con `--agent codex`
desde v2.64.0. Con esa forma, el primer prompt pide `get_context()` y, para
planificar, `get_plan_context()`, sin la instrucción de `ToolSearch` que Codex
no puede ejecutar. El recordatorio de modo plan sale al inicio, tras compactar
y en los prompts que contienen `plan`, `planificar`, `planificación`,
`enfoque`, `estrategia`, `approach`, `strategy` (o empiezan por `/plan`).
Después de salir por palabra clave no se repite en los 10 prompts siguientes.
Codex 0.167.0 envía en `permission_mode` la política de aprobación y no el
modo Plan, así que en Codex ese campo se ignora: una entrada a plan sin
palabra clave no recibe el recordatorio, y `mem doctor` lo declara
([sonda](evidence/hcd077/codex-0.167.0.md), [mediciones](evidence/hcd077/after.md)).

Para migrar una instalación anterior, ejecuta
`mem setup-mcp --scope global --agents codex` y autoriza de nuevo el hook en
Codex. Hasta entonces el hook antiguo funciona como antes y `mem doctor` lo
marca desactualizado.

`mem doctor` muestra el nivel efectivo, el uso del almacén de originales, el
estado por runtime y los ajustes adaptativos. Con `--strict`, un nivel `max`
sin almacén escribible produce un código de salida distinto de cero.
La escritura se comprueba sin borrar ningún original: se abre una
transacción y se revierte (HCD-086). Antes, cada `mem doctor` purgaba los caducados y,
con el almacén lleno, también originales vigentes. Purgar queda para
`mem pack purge` y para el paso que `mem doctor --fix` propone, y que hay que
confirmar, cuando el almacén llega al 90 %.

---

## 20. Socratica: refinamiento de prompts (`mem socratica`)

Socratica convierte un prompt en bruto en uno fiel y ejecutable (`refine`) o
examina los supuestos, la evidencia y las alternativas de una propuesta
(`scrutiny`). Hace como máximo tres preguntas con opciones y **no ejecuta nada
sin aprobación explícita**; al cancelar se conserva el original intacto.

El modo `specify` (2.40) prepara una idea, petición o mejora técnica como
entrada de `speckit-specify`: el agente completa por etapas la intención, el
alcance y las historias con sus criterios y entregas; gomemory comprueba cada
etapa, genera el texto final y lo ata a la revisión que la persona aprueba. Tras
un único `ack` concedido, el agente invoca `speckit-specify` una vez con ese
texto y comunica el resultado con `report`. Socratica no escribe la
especificación ni ejecuta la necesidad. Se pide desde el agente con
`/socratica-hu <texto>` (Claude Code y OpenCode) o
`$socratica prepara para speckit-specify: <texto>` (Codex); la terminal y la TUI
solo lo consultan y cancelan.

| Dónde | Cómo |
|---|---|
| Dentro del agente | `/socratica <texto>`, `/socratic-q <texto>` o `/socratica-hu <texto>` (habilidad instalada en `~/.claude/skills/`, `~/.codex/skills/` y `~/.config/opencode/skills/` por `mem install` global y `mem setup-mcp --scope global`; `mem update` actualiza las copias íntegras ya instaladas) |
| Terminal | `mem socratica refine [--mode refine\|scrutiny] [--client <agente>] [--print] [texto\|-]` |
| TUI | Tecla `p` en la lista principal; `r` abre el selector de harness y después el prompt |
| MCP | Herramienta única `socratica_flow` con campo `action`; exige `approve` y después `ack` antes de ejecutar |

```bash
mem socratica history [--client <agente>] [--show <id>] [--json]
mem socratica pending [--resume <id> | --cancel <id>]
mem socratica status                       # intercepción y capacidades por agente
mem socratica on|off --client <agente>     # intercepción automática (opt-in, solo con evidencia)
mem socratica private on|off               # sin historial para el proyecto
```

Cada flujo nuevo pide elegir Claude Code, Codex u OpenCode. El mismo harness
genera las preguntas, reescribe y recibe la tarea aprobada. La selección no se
recuerda para el siguiente flujo y no hay reemplazo automático ante un error.
`--client` omite el selector y es obligatorio sin TTY. La consola comparte los
paneles, selectores y progreso de `mem index`; `--print` reserva stdout para el
prompt aprobado. La disponibilidad del binario no garantiza autenticación o
cuota: un error del proveedor se muestra conservando el original.

Códigos de salida de `mem socratica`: 0 éxito, 1 uso o validación, 2 sin harness
disponible o sin `--client` cuando no hay TTY, 3 memoria no inicializada.
La intercepción nunca se activa por MCP.

Guía completa (prevención de duplicados, privacidad, ajustes `socratica_*` y
limitaciones): [socratica.md](socratica.md).


## 21. Supertools expand (`mem expand`)

`mem install` activa en Claude Code, Codex y OpenCode cuatro supertools que
actúan en los hooks del agente: **rules** (reglas de protección, incluida la de
serie `destructive-shell`), **shield** (inspección de configuraciones de
agentes), **flow** (sugerencias de las skills `verify-loop`, `search-first`,
`iterative-retrieval` y `strategic-compact`) e **instincts** (patrones
aprendidos con confianza). El contexto muestra cada instinct como patrón, usos y
fecha (`` `go test` · 40 usos · último 2026-10-24 (0.8) ``). Excluye los comandos
triviales de lectura y navegación y los que llevan más de 30 días sin
observarse. Desde la v2.66.1 se guarda solo el patrón, sin el comando ni sus
rutas; un comando que las reglas de herramientas nativas advierten o bloquean
no se aprende, y la promoción entre proyectos solo cuenta repositorios Git
fuera del directorio temporal, con los worktrees de un repositorio como uno
(detalle en [`expand.md`](expand.md#instincts)).

```bash
mem expand status                       # cableado, reglas, errores y activaciones
mem expand off|on [rules|shield|flow|instincts]
mem expand rules --check --event bash   # evalúa stdin: 0 allow, 1 warn, 2 block, 3 ilegible
mem doctor --shield                     # 2 con hallazgos critical, 1 con high
mem expand instincts list|confirm|reject|evolve <slug>
```

Además de `destructive-shell`, tres reglas de serie piden trabajar el código
con las herramientas del harness y con el grafo: `graph-before-grep` (buscar),
`native-read-over-shell` (leer) y `native-edit-over-scripts` (editar). Actúan
en todos los proyectos con gomemory y también sobre rutas de otros
repositorios. En Codex, que no tiene lectura nativa, avisan en lugar de
bloquear. Buscar texto literal en código (un mensaje o un comentario, como
`git grep -n 'no disponible' -- '*.go'`) solo genera un aviso, porque el grafo
no indexa cadenas. La edición por consola se bloquea también en Markdown,
plantillas, HTML y configuración del proyecto; el detalle está en
[expand.md](expand.md#reglas-de-herramientas-nativas).

Las reglas propias viven en `.gomemory/rules/*.md` y se versionan con el
proyecto. Un bloqueo de `destructive-shell` es una pausa: si el comando era
intencionado, ejecútalo en tu terminal o desactiva la regla. Es un guardarraíl,
no un sandbox. Formatos, límites, privacidad y compatibilidad por agente:
[expand.md](expand.md).


## 22. HCD: Harness Continual Development (`mem hcd`)

HCD lleva una unidad de trabajo (`fix`, `feature`, `evolution` o `technical`) desde la intención hasta una entrega verificada y cerrada con tu aprobación. Tiene dos carriles: la **ceremonia completa** y la **Vía rápida**, un atajo para el trabajo ordinario. Spec Kit convive aparte y HCD nunca escribe en `specs/`. La [guía SDD_HCD](Guia-SDD_HCD_GOMEMORY-v2.78.html) cuenta el recorrido con ejemplos.

### Cómo se usa

No escribes comandos. En el agente:

```text
/hcd inicia una corrección: <qué falla>      # Codex: $hcd
```

Desde la v2.71.0 (HCD-100) no hace falta pedirlo: el protocolo de gomemory y el método de plan piden al agente ejecutar `mem hcd show --json` antes de cambiar código y cuando apruebas un plan. Si no hay unidad activa, te propone tipo, carril y título y espera tu respuesta; si la rechazas, trabaja sin unidad. En Antigravity CLI la señal llega por el prompt, porque agy no envía el modo de la sesión: `/plan` (o `/grill-me`) entrega el método de plan y aprobar el artefacto del plan (`[Approved] …`) trae esta comprobación en lugar del recordatorio genérico (HCD-099).

El agente elige el carril y lo dice en una línea. La ceremonia completa se elige si hay decisiones abiertas que se afectan entre sí, riesgo alto o si la pides; el tamaño no cuenta. Si prefieres el otro carril, díselo.

| Paso | Skill | Completa | Vía rápida | Qué te pide a ti |
|---|---|---|---|---|
| 1 | `hcd` | ✓ | ✓ | Confirmar tipo, título y carril |
| 2 | `hcd-define` | ✓ (+ historias) | ✓ | Nada, salvo que falte un dato |
| 3 | `hcd-clarify` | ✓ | si hay dudas | Elegir una opción cuando algo cambia el contrato, los datos, la seguridad o el alcance |
| 4 | `hcd-approve` | ✓ | — | Revisión opcional con `splash` sin memoria y aprobación de la definición: «apruebo» o su revisión |
| 5 | `hcd-slice` | ✓ | — | Revisar los incrementos |
| 6 | `hcd-tasks` | ✓ | ✓ | Revisar las tareas y qué demuestra cada una |
| 7 | `hcd-implement` | ✓ | ✓ | Nada: el agente observa el rojo, implementa y verifica |
| 8 | `hcd-verify` | ✓ | ✓ | Leer el resultado |
| 9 | `hcd-fusion` | ✓ | con señales | Revisar los hallazgos de mantenibilidad aceptados o rechazados |
| 10 | `hcd-analyze` | ✓ | opcional | Revisar los hallazgos antes de implementar y de cerrar |
| 11 | `hcd-close` | ✓ | ✓ | Aprobar el cierre: «apruebo» o su revisión |

**Revisión con splash antes de aprobar (HCD-047, HCD-051, HCD-107).** En el paso 4 (`/hcd-approve`), el agente ofrece lanzar el subagente `splash` para revisar el documento con contexto cero antes de pedirte la aprobación. `splash` no recibe memorias del proyecto ni herramientas MCP; solo lee los archivos locales con una lente cerrada: rutas o símbolos que no existen, criterios que no se pueden comprobar y contradicciones internas. Un hallazgo `Blocker` frena la aprobación hasta corregirlo o descartarlo; `Major` y `Nit` son informativos. Cada unidad admite una sola ronda completa de `splash`. Si se corrigen hallazgos abiertos, la revalidación usa `--recheck` y se limita a comprobar esos mismos hallazgos, sin abrir otros nuevos.

**Revisión de mantenibilidad con `/hcd-fusion` (HCD-120, v2.75.0).** Después del último verde y antes de `mem hcd verify --stale`, el agente revisa el diff de la unidad con las reglas de la §16.1 «Diseño mantenible» y HCD-QUALITY-01 a 07: radio de impacto con `mem hcd impact --cycles --json`, archivos largos, duplicación y conceptos que se pueden fusionar. Es obligatoria en la ceremonia completa; en la Vía rápida se aplica solo si un archivo supera 1000 líneas, aparece un ciclo o el diff añade más de 300 líneas de producción, y si no se anota la omisión con su motivo. Cada hallazgo se convierte en una tarea nueva o en un rechazo justificado; si amplía el alcance, vuelve a `/hcd-clarify`. El informe va en la sección «## Fusión» del documento y debe citar la `work_revision` vigente. Desde la v2.77.0 (HCD-131) lo exige el motor: con todas las tareas en verde, `next_action` pide `hcd-fusion`, y `analyze` y `close` bloquean con `FUSION-MISSING` o `FUSION-INVALID` si la sección falta, cita otra revisión o no tiene `Resultado:`. En la ceremonia completa no vale `omitida:`; en la Vía rápida sí, con su motivo.

**Revisión externa opcional al terminar la fusión (HCD-133, v2.78.0).** Si la fusión se ejecutó, el agente pregunta una sola vez si quieres una revisión externa del diff: No (por defecto), ADM (Auditoría Defensiva Multilenguaje: un solo agente, la más barata), ACR (Revisión Adversarial por Consenso: dos revisores) o ambas. La pregunta incluye una nota que explica qué hace cada una. Sin tu confirmación no se lanza nada. ACR también funciona sin otros agentes, con dos revisores aislados en modo secuencial, y entonces declara la independencia `degraded`. Los hallazgos confirmados pasan a tarea nueva o a rechazo justificado, y el informe lo anota en la línea `Revisión externa:`. El motor no la exige para cerrar.

**Vigencia de librerías con HCD-DEPS-01 (HCD-122, v2.76.0).** Cuando una unidad añade o actualiza una dependencia en un manifiesto o lockfile, `/hcd-define` la valida sin clave. Consulta Context7 de forma anónima (por MCP o con la CLI `ctx7`) y contrasta la versión estable con el comando público del registro: `go list -m -u all`, `npm view <paquete> version`, `pip index versions <paquete>` o `mvn versions:display-dependency-updates`. La versión elegida y las fuentes se citan en «Antecedentes e impacto». Si Context7 no está disponible, se usa el registro y se documenta el motivo (HCD-123, v2.76.1). `/hcd-fusion` trata como hallazgo una dependencia sin esa validación. La regla aplica la Política Context7 de la §0 de la constitución 2.4.0.

Si una unidad de la Vía rápida resulta tener decisiones interdependientes, el agente la promueve a la ceremonia completa sin perder lo hecho.

### Instalación

`mem install` (alcance `project` o `global`) y `mem update` instalan las once skills en `~/.claude/skills/`, `~/.codex/skills/` y `~/.config/opencode/skills/`, en los agentes que tengas. En OpenCode añade también los comandos `/hcd*`.

En Codex, el sandbox `workspace-write` no puede escribir la base de gomemory. Hay que añadirla como raíz escribible:

```toml
# ~/.codex/config.toml
[sandbox_workspace_write]
writable_roots = ["/Users/<usuario>/.local/share/gomemory"]
```

O, para una sesión: `codex --add-dir ~/.local/share/gomemory`.

### Qué guarda y dónde

| Qué | Dónde |
|---|---|
| Intención, alcance, historias, aclaraciones, slices, tareas y evidencia (la escribe el motor) | `hcd/HCD-NNN-<slug>.md`, un solo documento por unidad |
| Unidad activa, evidencia, rectificaciones de rojo, aprobaciones, revisiones y reapuntes pendientes | Tablas `hcd_units`, `hcd_evidence`, `hcd_approvals`, `hcd_definition_reviews` y `hcd_pending_retargets` de la base del proyecto |
| Decisiones (carril, aclaraciones, aprobación, promoción, cierre) | Memorias `type=decision` enlazadas al documento |
| Unidad activa | Una por proyecto; aparece como «HCD activo» en el contexto de arranque |

### Reglas que conviene conocer

- **La casilla no es la prueba.** Una tarea solo está verificada cuando `mem hcd verify` ejecutó su comprobación y pasó. El motor marca la casilla y escribe la sección Evidencia; lo escrito a mano no cuenta.
- **La evidencia caduca.** Si cambia el código o las tareas, la evidencia anterior deja de valer y hay que volver a verificar. Se conserva en el documento como «caducada».
- **TDD en las correcciones.** En un `fix`, antes del cambio hay que observar que la reproducción falla (`--expect-fail`). Sin ese rojo no se puede cerrar.
- **Un rojo que pasó no se borra.** Si un intento con `--expect-fail` terminó en verde porque el comando no reproducía el fallo, `mem hcd rectify-red --evidence ID --reason ... --quote ...` añade una rectificación con motivo y cita. La evidencia original queda intacta, el evento no cuenta como verde ni como rojo observado, y el rojo obligatorio de la tarea 1 sigue pendiente.
- **Las aprobaciones son citas.** El motor guarda tu respuesta literal; vale «apruebo», «aprobar» o la revisión de 12 caracteres. Si cambias la definición después de aprobarla, la aprobación deja de valer; añadir slices o tareas no la anula.
- **La Constitución y el Playbook mandan.** El agente los lee una sola vez al definir la unidad (HCD-107) y cita únicamente sus huellas (`constitution_revision` y `playbook_revision`) en los pasos restantes. Si cambian después de aprobar la definición (`norms_changed: true`), `analyze` avisa y el cierre pide volver a aprobar con las reglas nuevas.
- **Vía rápida.** Define las tareas, implementa y verifica cada cambio, y revisa la evidencia antes de aprobar el cierre. Si pasas de una skill a otra en la misma sesión, sigue el `next_action` vigente. Al retomar la unidad, consulta `mem hcd show --json`. Consulta los [criterios de vigencia](HCD-VERIFICATION.md) si otra persona modificó el trabajo.
- **Traspaso directo desde un plan aprobado.** Si ya aprobaste un árbol de tareas atómicas, `mem hcd start --from-plan <archivo|->` crea la unidad con la intención, el alcance y el checklist ya rellenos, sin volver a descomponer el trabajo (HCD-107).
- **Medición de impacto en `implement`, `verify` y `analyze` (HCD-108).** `mem hcd impact` consulta CodeGraph (`affected -d 1`, `impact`, `cycles`) en solo lectura para mostrar qué pruebas cubren los archivos editados, qué símbolos dependen de uno dado y si hay ciclos de importación. Si CodeGraph no está disponible, cae al grafo Go interno declarando cobertura parcial (`go-graph` / `partial`) o `none` / `unavailable` si no hay índice.
- **`analyze` no escribe.** Clasifica los hallazgos en `CRITICAL`, `HIGH` y `MEDIUM`; con algún `CRITICAL` el cierre se rechaza. También adjunta `data.impact` de forma no bloqueante y añade el aviso `MEDIUM` `IMPORT-CYCLES` si detecta ciclos de importación.
- **Aviso al editar sin unidad.** En Claude Code, editar código sin unidad activa muestra un aviso una vez por sesión. Nunca bloquea.

### Política Git de HCD (`hcd_git_flow`, HCD-107)

Desde la v2.74.0, la skill HCD revisa la rama y los cambios locales antes de crear una unidad o retomar la edición, incluso con `hcd_git_flow=off`. Puedes reutilizar una rama para un lote. Crear una rama, cambiar de rama o continuar en una protegida requiere autorización explícita. Si hay cambios ajenos o la base no está clara, la skill se detiene antes de escribir.

Desde la v2.73.0, HCD desacopla Git de la ceremonia por defecto (`hcd_git_flow=off`). El motor sigue leyendo el estado del árbol para calcular huellas (`work_revision` y `fingerprint`) y lo expone como dato pasivo en `data.git`, pero no emite avisos de rama ni propone `git stash` ni `git add -A`. La integración de ramas, los commits, los PR/MR y las publicaciones quedan en `gitlab-release`.

Si un proyecto quiere avisos de Git dentro de HCD, puede elegir el modo con `mem settings`:

| Modo | Comportamiento |
|---|---|
| `off` (defecto) | Sin avisos de Git en `start`, `show`, `close` ni en el hook pre-edición. `data.git` sigue disponible. |
| `batch` | Sin avisos de rama durante el trabajo; al cerrar (`mem hcd close`) recuerda integrar el lote con `gitlab-release`. |
| `per-unit` | Avisa una vez en `start` si estás en una rama protegida, activa el aviso pre-edición de rama protegida (una vez por rama y sesión, sin bloquear) y en `close` propone commit selectivo y push de la unidad. |

```bash
mem settings --hcd-git-flow=off|batch|per-unit    # guarda hcd_git_flow en settings.json
mem settings --protected-branches=trunk,release   # ramas protegidas usadas en data.git y en per-unit
mem settings --protected-branches=                # vuelve a main, master y develop
mem settings --show                               # muestra la configuración efectiva
```

El prefijo de rama sugerido sale del tipo de unidad: `feature/` para `feature` y `evolution`, `bugfix/` para `fix` y `chore/` para `technical`. Las ramas se entrecomillan con comillas simples para evitar interpretación del shell. Con HEAD separado no hay aviso de rama. El hook pre-edición lee `.git/HEAD` directamente, también en un worktree, para respetar su plazo.

### Desde la terminal

La terminal es la vía de respaldo. `mem hcd` sin argumentos muestra el uso. `--json` y `--client` van antes de `--`. `--client` acepta `claude`, `codex`, `opencode`, `antigravity`, `gemini`, `agy`, `pi`, `terminal` y `tui`.

```bash
mem hcd start --kind fix --lane fast --title "Guardado pierde datos" --why "fix claro"
# O importando un plan atómico ya aprobado (árbol Markdown o JSON):
mem hcd start --kind evolution --lane fast --title "Medición de impacto" --why "plan aprobado" --from-plan plan.md
mem hcd show --json                              # paso, tareas y siguiente skill
mem hcd impact --json                            # tests afectados del diff actual (o --files / --symbol / --cycles)
mem hcd clarify --ask "¿Incluye borradores?"     # abre Q1; luego: --id Q1 --answer "no"
# Una respuesta que solo nombra la opción ("2", "b)", "opción 1") se rechaza desde la v2.66.0:
mem hcd clarify --id Q2 --answer "2 — cerrar la sesión aunque falle la limpieza"
# Examen socrático de la definición (carril full, antes de aprobar):
mem hcd review --kind socratic --action complete --revision <rev> --operation-id op-soc-1 --input examen.json
# Decisión splash (aceptar u omitir explícitamente):
mem hcd review --kind splash --action accept --revision <rev> --operation-id op-acc-1 --quote "acepto splash"
# Si se acepta, inicio y resultado de la ronda completa de splash (máximo 1 por unidad):
mem hcd review --kind splash --action start --revision <rev> --operation-id op-start-1 --attempt att-1
mem hcd review --kind splash --action complete --revision <rev> --operation-id op-comp-1 --input informe.json
# Revalidación acotada a hallazgos abiertos de la ronda anterior:
mem hcd review --kind splash --action start --recheck --revision <rev> --operation-id op-start-2 --attempt att-2
mem hcd review --kind splash --action complete --recheck --revision <rev> --operation-id op-comp-2 --input recheck.json
# Si hay un Blocker y se descarta con cita explícita:
mem hcd review --kind splash --action dismiss --revision <rev> --operation-id op-dism-1 --finding B1 --quote "descarto B1 por bloqueo inmediato"
# Omitir splash explícitamente (ej. tras intento fallido o indisponible):
mem hcd review --kind splash --action skip --revision <rev> --operation-id op-skip-1 --quote "omito splash"
mem hcd approve --quote "apruebo"                # solo carril full
mem hcd verify --task 1 --expect-fail -- 'go test ./save -run TestGuardar'   # rojo
mem hcd verify --task 1 -- 'go test ./save -run TestGuardar'                 # verde
# Un solo argumento tras -- es una línea de shell; varios se entrecomillan uno a uno
# (en Windows, si alguno lleva espacios o metacaracteres, pásalo como una sola cadena).
# Rectificar un intento de rojo cuyo comando pasó:
mem hcd rectify-red --evidence <ID> --reason "no reproducía el fallo" --quote "corregido por el equipo"
mem hcd analyze --json
mem hcd rename [unidad] --title "Nuevo título"   # renombra título y archivo (cualquier estado)
mem hcd close --quote "apruebo"
```

| Código | Exit | Significa |
|---|---|---|
| `usage` | 2 | Comando o flag inválido |
| `not_found` | 3 | Unidad inexistente o ninguna activa |
| `not_allowed`, `invalid_quote`, `validation` | 5 | El paso no permite la acción, la cita no vale o falta un dato |
| `internal` | 1 | Error del motor |

`analyze` también revisa la calidad del documento sin gastar tokens (v2.49.0).
Son avisos `MEDIUM` y ninguno impide cerrar:

| Aviso | Cuándo aparece |
|---|---|
| `TASK-NO-FILE` | Una tarea no dice qué archivo o directorio toca. |
| `PATH-MISSING` | Una ruta citada entre comillas invertidas no existe. Solo desde `verify`: antes, puede ser un archivo que la unidad todavía va a crear. El sufijo de líneas no cuenta como parte de la ruta: `:12`, `:12:3`, `:152-159`, `:160,190` o, desde la v2.50.1, `:52/55`. Desde la v2.62.1 tampoco avisa de un método MCP como `resources/templates/list`, ni de un nombre sin directorio como `cmd_mcp.go` si el documento cita también su ruta completa. Desde la v2.62.2 el filtro de métodos es una lista exacta: una ruta o un directorio ausente bajo `tools/`, `server/` o `resources/` vuelve a avisar. |
| `CHEAPEST-FILLER` | La «Alternativa más barata» es un «ninguna» o «n/a» sin motivo. |
| `IMPORT-CYCLES` | `codegraph cycles` detectó uno o más ciclos de importación en el proyecto (v2.73.0, HCD-108). |

### Historial de decisiones (HCD-046)

Cada unidad tiene una **ficha** en la memoria: una sola memoria `decision` con
`topic_key` `hcd/HCD-NNN`. Lleva tipo, carril, estado, intención, motivo,
aclaraciones `Qn → respuesta`, alternativa descartada, aprobaciones, alcance y
archivos citados. El motor la actualiza en Start, Clarify (al responder),
Approve, Close, Cancel y Promote. Ya no crea una memoria suelta por paso
(«HCD-041: cerrada»).

Cada informe de `docs/audits/` tiene también su ficha (`discovery`, `topic_key`
`audit/<archivo>`), con veredicto, hallazgos y estado de cierre.

Las fichas se enlazan con los archivos que citan (tabla `memory_files`). Al
editar uno de esos archivos, el contexto de edición muestra primero las fichas
de unidades y lo anclado por el agente, y después las auditorías.

Desde la v2.66.0 (HCD-082) el historial se mantiene solo: `mem hcd history`,
la tool `hcd_history`, `mem plan-context` y `get_plan_context` crean las fichas
que faltan y actualizan las desfasadas antes de responder. Eso cubre una
edición del documento entre pasos, una unidad traída de otro worktree y una
auditoría nueva. El primer refresco de un proyecto con mucho atraso tarda unos
0,25 s; después, unos 0,04 s. Si falla, la consulta responde con lo que haya.
Ese refresco nunca borra: retirar las memorias sueltas de pasos sigue siendo
cosa de `mem hcd index --apply`.

```bash
mem hcd index                 # vista previa: qué fichas crearía o actualizaría y qué memorias de pasos retiraría
mem hcd index --apply         # escribe las fichas y retira las memorias sueltas de pasos (idempotente)
mem hcd history               # todas las fichas, en orden cronológico
mem hcd history topic_key     # las que mencionan un texto
mem hcd history --file adapters/secondary/persistence/memory.go   # las que citan un archivo
```

`mem hcd index` solo borra memorias `decision` cuyo título coincide exactamente
con un paso antiguo («HCD-NNN: carril fast», «… aclaración Q1», «… definición
aprobada», «… cerrada», «… cancelada», «… promovida a la ceremonia completa»).
Nunca toca bugfix, discovery ni otras memorias que mencionan una unidad. También
indexa los documentos `hcd/HCD-*.md` que no tienen fila en el motor (por
ejemplo, creados en otro worktree). Desde un agente, la tool MCP `hcd_history`
(`text`, `file`) devuelve el mismo listado que la CLI, y `hcd_rename` (`unit`,
`title`) permite renombrar una unidad en cualquier estado actualizando su ficha
y reapuntando en SQLite las memorias que citaban la ruta anterior. Si el
archivo se movió o se editó el `# título` a mano, `mem hcd show` reconcilia el
cambio de forma automática.

### Subagente splash: revisor sin contexto (HCD-047, HCD-051)

`splash` es el revisor sin contexto (el «goldfish» del modelo Elephant-Goldfish,
con nombre propio de gomemory: la gota que salpica sin arrastrar memoria). Lee
solo el documento que se le indica y el código vivo. gomemory no le inyecta
aviso, tools de memoria ni instrucciones globales. Desde la v2.51.0, `mem setup`
lo instala en los cuatro agentes, solo donde el agente ya tiene su
configuración, y `mem uninstall` lo retira.

| Runtime | Dónde se instala | Cómo se lanza | Qué hace gomemory |
|---|---|---|---|
| Claude Code | `~/.claude/agents/splash.md` (`tools: Read, Grep, Glob`, sin MCP, `omitClaudeMd: true`) | Subagente de tipo `splash` | `SubagentStart` no le añade contexto (`agent_type: splash`) |
| OpenCode | `~/.config/opencode/agents/splash.md` (`mode: subagent`, solo `read`, `grep` y `glob`) | Subagente `splash` (herramienta `task`) | El plugin no le inyecta el aviso de subagente |
| agy | `~/.gemini/config/agents/splash/agent.md` (`subagent: true`, `inheritMcp: false`) | `invoke_subagent` con `TypeName: "splash"` | El `SessionStart` del hijo no recibe el aviso |
| Codex | `~/.codex/agents/splash.toml` (`sandbox_mode = "read-only"`) | `spawn_agent(agent_type: "splash", fork_turns: "none")` | Si falta `fork_turns: "none"`, el `pre-tool` del raíz avisa de que heredaría la conversación |

Las rutas de agy y Codex salen de un sondeo en sesiones reales (agy 1.5.3 y
Codex 0.167.0, 2026-11-07): los dos leen agentes propios en archivo y siguen sus
instrucciones. En las cuatro sesiones, `splash` encontró los dos errores
sembrados en un documento de prueba (una ruta que no existe y un criterio que
no se puede comprobar).

Limitación de Codex: el hijo de `spawn_agent` hereda los servidores MCP
globales, gomemory incluido, y el archivo del agente no lo impide (se probaron
`enabled = false` y `enabled_tools = []`). Con `fork_turns: "none"` no recibe la
conversación, y sus instrucciones le prohíben usar herramientas MCP, pero ese
aislamiento es por instrucción, no impuesto. También conserva el `AGENTS.md`
global que Codex carga siempre. En agy, `inheritMcp: false` sí lo deja sin MCP.

#### Revisión splash antes de aprobar

En la ceremonia completa, `/hcd-approve` ofrece lanzar `splash` sobre el
documento de la unidad antes de presentarte la definición. Tú decides en cada
unidad. La lente busca rutas citadas que no existen, criterios que no se pueden
comprobar, supuestos sin evidencia y contradicciones entre secciones.

- Los hallazgos llegan antes de la definición, cada uno con severidad, cita,
  problema y la pregunta que lo resolvería.
- Un **Blocker** frena la petición de la cita hasta que lo corrijas o lo
  descartes de forma explícita. Major y Nit son informativos: el agente propone
  la corrección y tú decides.
- Si `splash` no está disponible, el agente lo dice en una línea (lo instala
  `mem setup`) y la aprobación sigue sin la revisión.

Conviene porque corregir antes de aprobar no cuesta nada. Después de aprobar,
cambiar la definición obliga a aprobarla otra vez y a repetir todas las
verificaciones.

### Revisión de la definición: examen socrático y splash (HCD-057, v2.53.0)

En la ceremonia completa (`lane: full`), el motor exige que la definición actual tenga un examen socrático registrado y vigente antes de permitir la aprobación, y una decisión explícita de `splash` (completada con blockers resueltos u omitida).

#### Contrato de `mem hcd review`

```bash
mem hcd review [unidad] --kind socratic|splash --action <acción> --revision <revisión> --operation-id <id> [--input ARCHIVO|-] [--quote <cita>] [--attempt <attempt_id>] [--reason <motivo>] [--finding <id>] [--json] [--client <agente>]
```

#### 1. Examen socrático (`--kind socratic`)
- **Acción**: `--action complete`.
- **Entrada**: recibe JSON vía `--input <archivo>` o stdin (`--input -`) con `summary` (no vacío) y `questions` (de cero a tres preguntas).
  - Cero preguntas es válido cuando el contexto basta, pero debe justificarse en `summary`.
  - Cada pregunta incluye `text`, `status` (`answered` u `omitted`), y opcionalmente `answer` (requerida si `answered`), `blocking` y `clarification_id`.
  - Registrar una omisión no cierra preguntas bloqueantes; los bloqueos se resuelven en el documento mediante `mem hcd clarify`.
- **Ejemplo**:
  ```bash
  mem hcd review HCD-001 --kind socratic --action complete --revision a1fa639ae55a --operation-id op-soc-1 --input examen.json --client antigravity
  ```

#### 2. Revisión splash (`--kind splash`)
- **Aceptación**: `--action accept --quote "<cita de aceptación>"`. Aceptar no equivale a completar.
  ```bash
  mem hcd review HCD-001 --kind splash --action accept --revision a1fa639ae55a --operation-id op-acc-1 --quote "acepto la revisión splash"
  ```
- **Omisión**: `--action skip --quote "<cita de omisión>"`.
  ```bash
  mem hcd review HCD-001 --kind splash --action skip --revision a1fa639ae55a --operation-id op-skip-1 --quote "omito splash por alcance acotado"
  ```
- **Intento en curso**: `--action start --attempt <id_intento>`. Registra que un revisor arrancó.
  ```bash
  mem hcd review HCD-001 --kind splash --action start --revision a1fa639ae55a --operation-id op-start-1 --attempt att-1
  ```
- **Resultado completado**: `--action complete --input informe.json`. El informe contiene `attempt_id`, `summary` y lista de `findings` con `id`, `severity` (`Blocker`, `Major` o `Nit`), `problem`, `quote` y `question`.
  ```bash
  mem hcd review HCD-001 --kind splash --action complete --revision a1fa639ae55a --operation-id op-comp-1 --input splash-report.json
  ```
- **Intento fallido o indisponible**: `--action fail` o `--action unavailable`, indicando `--attempt <id_intento> --reason "<motivo>"`.
  ```bash
  mem hcd review HCD-001 --kind splash --action fail --revision a1fa639ae55a --operation-id op-fail-1 --attempt att-1 --reason "timeout de ejecución"
  mem hcd review HCD-001 --kind splash --action unavailable --revision a1fa639ae55a --operation-id op-unav-1 --attempt att-2 --reason "runtime sin soporte de subagentes"
  ```
  Un intento fallido o indisponible no autoriza la aprobación; la persona debe reintentar o registrar una omisión explícita (`--action skip`).
- **Descarte de Blocker**: `--action dismiss --finding <id> --quote "<cita de descarte>"`. Un Blocker frena la aprobación hasta corregirse o descartarse; Major y Nit son puramente informativos.
  ```bash
  mem hcd review HCD-001 --kind splash --action dismiss --revision a1fa639ae55a --operation-id op-dism-1 --finding B1 --quote "descarto B1 porque la base usa bloqueo inmediato"
  ```

#### 3. Reanudación e invalidación de revisión
- **Reanudación**: si se retoma una unidad con la misma revisión, reejecutar la misma operación es idempotente y devuelve el evento original sin abrir nuevas rondas.
- **Caducidad**: cualquier cambio en el documento que altere `definition_revision` (incluso una corrección editorial) invalida automáticamente el examen socrático y la decisión splash previos, sin borrarlos del historial. Los cambios normalizados (como espacios o saltos de línea finales que no alteran la huella) conservan la vigencia.

#### 4. Diferimiento en modo plan
En modo plan (plan mode), las herramientas y skills HCD conducen el examen y la oferta en la conversación, absteniéndose de ejecutar comandos mutantes de `mem hcd review` hasta que el anfitrión autorice la ejecución.

#### 5. Aislamiento por instrucciones
En Codex, el lanzamiento mediante `spawn_agent(agent_type: "splash", fork_turns: "none")` confía en el aislamiento por instrucciones del prompt (el subagente recibe la orden de no consultar MCP), no en un aislamiento impuesto por el runtime. En agy, `inheritMcp: false` sí restringe el acceso a herramientas MCP.

## Temas de la terminal (v2.29.0)

La TUI incluye goMemory oscuro, goMemory claro y Matrix. Pulsa `c` para abrir
Configuración y `t` para alternar los temas, o selecciona «Tema visual» y pulsa
Enter. La elección se aplica al instante y se guarda por proyecto.

La consola presenta el logo de goMemory y muestra progreso durante el indexado.
Consulta [Temas de terminal](./CONSOLE-THEMES.md) para seleccionar la apariencia
con `GOMEMORY_THEME` y conocer el comportamiento de `NO_COLOR` y `COLORFGBG`.


## Consola y presentación (v2.30.0)

La salida humana comparte jerarquía, espaciado y ancho visible en todos los
comandos; la salida redirigida o con `--json` conserva su texto original,
byte a byte, sin logos ni colores.

- `mem --no-motion <comando>` (o `GOMEMORY_NO_MOTION=1`) desactiva las
  animaciones y conserva los colores.
- `mem help <comando>` muestra la ayuda de una familia (ej.
  `mem help install`); `mem <comando> --help` lista sus opciones registradas.
- La cabecera con el logo solo aparece en comandos de lectura humana y nunca
  ante `--json`/`--format`. El contenido de una búsqueda no la altera:
  `mem search json` muestra la cabecera igual que cualquier otra consulta.
- `GOMEMORY_THEME` admite `dark`, `light`, `matrix` y `auto`, en cualquier
  mayúscula y con espacios; cualquier otro valor infiere el tema desde
  `COLORFGBG`. Los casos exactos viven en `assets/theme-resolution-cases.json`
  y se verifican en Go y en el instalador TypeScript.
- `mem install` en una terminal rica muestra un flujo en vivo con un resumen
  final (`Flow`); con `--events` emite NDJSON v1 por stdout (eventos `start`,
  `step` y `complete`) y los registros humanos por stderr, para que el
  instalador TypeScript (`installer/`) lo consuma sin interpretar texto.


## Consola, instalación y CodeGraph (v2.31.0)

- `mem` sin argumentos muestra un índice compacto por flujos; `mem help
  <comando>` detalla cada familia y `mem <comando> --help` sus opciones.
- Los comandos sin opciones (`seed`, `compact`, `project`, `version`,
  `update-check`) rechazan argumentos con código 2; una flag inválida también
  termina con código 2 en todos los comandos.
- `mem index` y los reportes de estado (`usage`, `doctor`, listados) presentan
  un flujo con pasos planificados y un resumen final con siguiente acción.
  Cancelar una instalación (`Ctrl+C`, cierre de terminal) detiene todo el
  árbol de procesos, sin dejar instaladores huérfanos.
- CodeGraph se autodetecta en el PATH cuando `code_graph_providers` está
  vacío; con la lista explícita se fija orden o exclusión. Con CodeGraph
  activo, `mem install` conecta su servidor MCP a los agentes que aún no lo
  tengan (`codegraph install --target <faltantes> --location global --yes`,
  previa comprobación de identidad; nunca `--target auto`) y `mem doctor` muestra en qué agentes está
  conectado.
- `scripts/visual-smoke.py ./mem` verifica la presentación por PTY
  (temas × anchos × comandos) y la instalación real en un HOME aislado.


## Idioma del proyecto y `mem lang` (v2.52.0)

gomemory carga los idiomas disponibles desde `infrastructure/templates/locales/<código>/` (`es` por defecto y `en` para inglés) y guarda la preferencia de cada proyecto en `.memory/settings.json` (`language`).

- `mem install .` pregunta el idioma en terminales interactivas y acepta `--lang es|en` en modo no interactivo (`mem install . --yes --lang en`).
- `mem lang en` o `mem lang es` cambian el idioma al instante; sin argumentos, `mem lang` abre un selector numerado en la terminal. También funciona `mem settings --lang en`.
- El cambio se aplica en la siguiente llamada a `get_context`, `get_plan_context`, `mem://context`, `mem context` y en los avisos de los hooks (`nudge` y modo plan), sin reiniciar el servidor MCP ni la sesión del agente.
- Las instrucciones MCP (el protocolo que el agente recibe al conectarse, `initialize.instructions`) también siguen el idioma del proyecto desde HCD-101. Como se envían al conectar, tras `mem lang` hay que reconectar el servidor MCP o abrir una sesión nueva para recibirlas en el idioma nuevo.
