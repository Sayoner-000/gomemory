# Data Intensive Design

Método para diseñar, revisar o diagnosticar sistemas que guardan, mueven o
derivan datos: esquemas, almacenamiento, migraciones, compatibilidad entre
versiones, concurrencia y transacciones, réplicas, colas, cachés e índices
derivados. Antes de aplicar nada filtra qué ejes afectan al caso, para que una
herramienta local con una base embebida no acabe con un diseño distribuido.

Funciona en cualquier agente. Si el agente tiene conectada la memoria de
gomemory, también consulta las decisiones previas del tema, usa el grafo de
código para saber quién lee y escribe cada dato, y guarda la ficha o la causa
raíz como memoria del proyecto.

## Instalación

### Con gomemory (recomendado)

```bash
mem setup-mcp --scope global
```

`mem install` con alcance global y `mem update` la instalan y la mantienen al
día. Se copia a los agentes que ya existen en tu equipo: `~/.claude/skills/`,
`~/.codex/skills/`, `~/.config/opencode/skills/` y `~/.gemini/config/skills/`
(agy). Junto a cada copia queda `.gomemory-skill.json`, con la versión de `mem`
y el hash del contenido. Con alcance de proyecto no se escribe.

### Manual

```bash
mkdir -p ~/.claude/skills/data-intensive-design
cp SKILL.md ~/.claude/skills/data-intensive-design/
```

Sustituye `~/.claude` por `~/.codex` o `~/.config/opencode` según tu agente.

### Desde curl (sin gomemory)

```bash
SKILL_DIR=~/.claude/skills   # o ~/.codex/skills, ~/.config/opencode/skills
mkdir -p "$SKILL_DIR/data-intensive-design"
curl -fsSL https://raw.githubusercontent.com/Sayoner-000/gomemory/main/skills/data-intensive-design/SKILL.md \
  -o "$SKILL_DIR/data-intensive-design/SKILL.md"
```

Reinicia el agente para que la detecte.

## Uso

El agente la activa cuando pides diseñar o revisar la arquitectura de datos de
una funcionalidad, elegir base de datos o formato, planificar una migración de
esquema, razonar sobre consistencia, reintentos o idempotencia, o explicar
pérdidas, duplicados y lecturas incoherentes. También puedes invocarla por
nombre (`/data-intensive-design`).

```
Revisa con data-intensive-design cómo maneja la concurrencia el acceso a SQLite.
```

```
Diseña con data-intensive-design el almacenamiento del historial de exportaciones.
```

```
Diagnostica con data-intensive-design por qué aparecen notificaciones duplicadas
tras un reintento.
```

## Modos

| Modo | Entrada | Salida |
|---|---|---|
| Diseñar | Funcionalidad o sistema nuevo | Ficha de datos con ejes activos, decisiones y alternativas descartadas |
| Revisar | Diseño o código existente | Hallazgos con eje, severidad, evidencia y propuesta de cierre |
| Diagnosticar | Síntoma observado | Hipótesis reproducida y causa raíz |

## Licencia

Apache-2.0
