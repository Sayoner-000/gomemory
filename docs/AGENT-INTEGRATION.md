# Integración de un agente cualquiera con el modo plan atómico

Este documento define el contrato del modo plan atómico de gomemory. Los formatos de cada agente
(Claude Code, OpenCode y los que se añadan) traducen este contrato. Un agente que cumpla lo que
sigue obtiene la garantía completa aunque gomemory no lo conozca de antemano, y puede implementarlo
sin leer el código de gomemory.

## Los tres niveles

Un agente pide lo que puede sostener. Ninguno es obligatorio salvo el tercero.

| Nivel | Qué debe poder hacer el agente | Qué obtiene |
|---|---|---|
| 1. Garantía de forma | Invocar un comando antes de mostrar el plan a la persona y respetar la decisión que recibe | Un plan sin forma de árbol no llega a la persona |
| 2. Contexto al planificar | Inyectar texto en el contexto del modelo al entrar en modo plan | Método de descomposición e historial disponibles antes de redactar |
| 3. Piso textual | Recibir las instrucciones que el servidor MCP entrega al conectarse, o leer un archivo de instrucciones de nivel usuario | Protocolo, recordatorio por turno y envoltorio nativo |

## Nivel 1: garantía de forma

### Invocación

```bash
mem hook plan-guard                   # dialecto detectado automáticamente
mem hook plan-guard --emit=neutral    # dialecto forzado
```

Se invoca justo antes de presentar el plan a la persona, cuando el agente ya lo ha redactado por
completo.

### Entrada (stdin)

La forma mínima y siempre válida:

```json
{ "plan": "texto completo del plan tal como se presentaría" }
```

También se acepta texto plano por stdin: si el contenido no es JSON, se toma íntegro como el plan.
Un agente que ya tenga su propia envoltura puede enviarla: si contiene el plan en un campo conocido,
se reconoce (ver «Dialectos»).

### Salida en el dialecto `neutral` (por defecto)

| Decisión | Código de salida | stdout | stderr |
|---|---|---|---|
| Permitir | `0` | vacío | vacío |
| Devolver el plan | `≠ 0` | vacío | motivo legible, para dárselo al modelo |

El agente solo tiene que implementar esto: si el código de salida no es cero, no muestra el plan,
entrega al modelo lo que llegó por stderr y le pide que lo presente otra vez.

### Salida en el dialecto `json`

```json
{ "decision": "deny", "reason": "…" }
```

y `{ "decision": "allow" }` para permitir. El código de salida es `0` en ambos casos, porque la
decisión viaja en la salida.

### Garantías que el agente puede dar por hechas

1. Nunca bloquea por un fallo propio. Ante un payload ilegible, un estado corrupto, una memoria no
   inicializada o un error interno, permite.
2. Devuelve el plan como máximo una vez por episodio, así que la persona no puede quedar atrapada en
   un bucle.
3. No actúa sobre solicitudes triviales: un plan de un solo paso pasa siempre.
4. No consulta la base de datos y responde en menos de 50 ms.
5. La persona puede apagarlo con `plan_guard_disabled` en la configuración; apagado, permite
   siempre.

### Cierre del episodio

```bash
mem hook plan-approved    # con {"plan":"…"} por stdin
```

Se invoca cuando la persona aprueba el plan. Guarda la decisión en la memoria del proyecto y cierra
el episodio, de modo que el siguiente plan vuelve a evaluarse. Un agente que implemente el nivel 1
debería implementar también esta llamada; si no lo hace, el sistema degrada hacia permitir.

## Nivel 2: contexto al planificar

```bash
mem hook plan-entered     # devuelve el documento en el dialecto que corresponda
mem plan-context          # equivalente sin envoltura de hook, para inyección directa
```

Se invoca al entrar en modo plan, antes de que el modelo redacte.

Devuelve el método de descomposición atómica seguido del historial del proyecto, ajustado al
presupuesto del documento (9500 caracteres por defecto, configurable con `--budget`). El método va
siempre completo; el historial se recorta si hace falta, con una indicación de cómo recuperar el
resto, y nunca se corta a mitad de frase. El hook adapta la salida al dialecto del agente.

Si el agente no puede inyectar texto en ese momento, el nivel 3 cubre el hueco con un recordatorio
de una línea en cada turno.

## Nivel 3: piso textual (todo agente lo tiene)

| Vía | Comando | Cuándo |
|---|---|---|
| Bloque de protocolo en `initialize.instructions` | `mem mcp` (el propio servidor) | En cada conexión, sin instalar nada |
| Recordatorio por turno | `mem hook nudge` | En cada turno, si el agente puede inyectar texto |
| Envoltorio nativo del método | lo escribe la instalación | Una vez, si el agente tiene formato propio de habilidad o comando |

No existe una vía de archivos de instrucciones: gomemory no escribe `AGENTS.md` ni `CLAUDE.md`.
`mem setup-mcp --scope global` retira, con copia junto al archivo, los bloques completos que dejaron
versiones anteriores; un bloque sin marcador de cierre queda intacto y se informa.

El bloque que se escribía en esos archivos duplicaba el que el servidor entrega en
`initialize.instructions`, y una de las dos copias podía quedar desactualizada.

MCP cubre el piso textual: el cliente recibe el bloque al conectarse, sin instalar nada. Algunos
clientes truncan ese texto, así que las reglas van antes que la lista de herramientas. El baseline
universal llega en el contexto de sesión. `mem doctor` reporta el canal de instrucciones como
«no aplica», con el motivo declarado, y solo avisa si queda un bloque heredado.

`mem hook nudge` está pensado para agentes sin el sistema de eventos de Claude Code: escribe en
stdout el texto del turno (recordatorio de guardado, de compactación o de modo plan) o nada. Se
invoca al comienzo de cada turno y su salida se inyecta como contexto.

## Dialectos

El dialecto se detecta a partir de lo que el agente envía y se puede forzar con `--emit`:

| Dialecto | Se detecta por | Devolver el plan se expresa como |
|---|---|---|
| `neutral` | nada reconocible (por defecto) | código de salida ≠ 0 + motivo por stderr |
| `json` | `--emit=json` | `{"decision":"deny","reason":"…"}`, código 0 |
| `claude` | payload con la envoltura de eventos de Claude Code | `hookSpecificOutput.permissionDecision: "deny"` + motivo, código 0 |
| `text` | `--emit=text` | motivo por stdout, código 0 |

Un dialecto nuevo solo añade una traducción de salida; el motor de decisión no cambia.

## Declararse en el registro (opcional)

Un agente puede usar el contrato sin estar en el registro de capacidades: basta con que invoque los
comandos. Si se declara, la instalación le escribe el piso textual en las rutas correctas y
`mem doctor` lo enumera con su estado real. Se declaran el nombre, el dialecto, los niveles
soportados y los ámbitos.

## Ejemplo mínimo con un agente ficticio

```bash
#!/usr/bin/env bash
# Nivel 1 completo para un agente imaginario que llama a este script
# antes de mostrar un plan y después de aprobarlo.
plan_file="$1"; phase="$2"

case "$phase" in
  before-present)
    if ! reason=$(mem hook plan-guard < "$plan_file" 2>&1 >/dev/null); then
      printf 'PLAN DEVUELTO: %s\n' "$reason"   # dáselo al modelo y pídele otro intento
      exit 1
    fi ;;
  approved)
    jq -Rs '{plan:.}' < "$plan_file" | mem hook plan-approved ;;
esac
exit 0
```

Ese script es la base del test de agnosticismo del proyecto
(`tests/integration/foreign_agent_test.go`): un cliente que imita a un agente desconocido obtiene la
garantía completa sin cambios en gomemory.

## Antigravity CLI (`agy`)

`mem install --agents agy` escribe el MCP y los hooks en `~/.gemini/config` e instala allí las skills. Guarda antes una copia de cada archivo y reemplaza el grupo manual `gomemory-lifecycle`. Cada hook ejecuta `mem hook agy <evento>`.

| Evento de agy | gomemory |
|---|---|
| `SessionStart` | contexto de arranque |
| `PreInvocation` (primera del turno) | contexto del prompt; con `/plan`, documento de plan; con `[Approved] …`, compuerta HCD |
| `PreInvocation` (siguientes del turno) | recordatorio de guardado, si toca |
| `PreToolUse` | reglas de `expand`; responde `allow` o `deny`; con `ask_question`, aviso de guardar las decisiones |
| `PostToolUse` | actividad; no recibe la salida de la herramienta |
| `Stop` | checkpoint del turno |

agy no envía el modo de la sesión en los hooks, ni con `--mode plan`: la entrada a plan se reconoce por `/plan` (o `/grill-me`) al inicio del prompt, como comando y no como ruta ni mención (HCD-101), y la aprobación nativa de un artefacto por el prompt `[Approved] …` (HCD-099). En agy no hay compresión automática de salidas ni aviso tras compactar. `allow` no aprueba nada: la decisión sigue siendo de los permisos de agy. Un `{}` sin `decision` en `PreToolUse` deniega la herramienta en agy 1.5.28, así que un hook que no decide no debe escribir nada. `mem doctor` solo acepta las series cuyo contrato de hooks se observó en una sesión real, cada una con su evidencia: la 1.4.x (`docs/evidence/hcd015/`) y la 1.5.x (`docs/evidence/hcd100/agy-1.5.28.md`, HCD-100). Cualquier otra sale desactualizada «sin comprobar» y sin corrección automática, porque reinstalar no la arregla. También sale desactualizado, esta vez con corrección, un `hooks.json` que no cubre todos los eventos y filtros del instalador, como el filtro de `PreToolUse` anterior a v2.71.0 sin `ask_question` (HCD-101). Las skills se instalan en `~/.gemini/config/skills`, la carpeta global de agy. La instalación también convierte a rutas absolutas las entradas de `skills.json` que empiezan por `~`, porque agy las descarta. Evidencia: `docs/evidence/hcd015/`.

## Subagente splash: revisor sin contexto

Un agente que integre soporte para el revisor sin contexto (`splash`, HCD-047 y HCD-051) debe cumplir tres condiciones de aislamiento:

- Omitir el contexto inicial: si `agent_type` es `splash` o el subagente se lanza con ese nombre, el hook de inicio no debe inyectar memorias previas ni bloques de integración MCP.
- Limitar las herramientas: el subagente solo debe tener acceso a herramientas de lectura del sistema de archivos (`read`, `grep`, `glob`), sin herramientas de memoria.
- Evitar la herencia de conversación: en arneses que permitan bifurcar turnos (como `spawn_agent` en Codex), la llamada debe forzar `fork_turns: "none"`.

El comando `mem setup` instala estas plantillas en Claude Code (`~/.claude/agents/splash.md`), OpenCode (`~/.config/opencode/agents/splash.md`), agy (`~/.gemini/config/agents/splash/agent.md`) y Codex (`~/.codex/agents/splash.toml`).

## Ver también

- `mem doctor [--json] [--strict]`: reporte de cobertura de canales por agente.
- [MANUAL.md](./MANUAL.md): comandos del CLI en general.
- [architecture.md](./architecture.md): cómo encajan los hooks y el registro de capacidades.
