# Instalación de gomemory

> Repositorio: [github.com/Sayoner-000/gomemory](https://github.com/Sayoner-000/gomemory)

---

## 0. Instalación universal (recomendada)

Se instala el binario `mem` publicado en GitHub Releases y se deja en el PATH.
No requiere Go, Git ni compilar. En Linux y macOS lo hace un script; en Windows,
la descarga del zip del release.

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/Sayoner-000/gomemory/main/scripts/install.sh | bash
```

```powershell
# Windows (PowerShell): binario del release con verificación SHA-256
$base = "https://github.com/Sayoner-000/gomemory/releases/latest/download"
$dir  = "$env:LOCALAPPDATA\Programs\gomemory"
Invoke-WebRequest "$base/mem_windows_amd64.zip" -OutFile "$env:TEMP\mem.zip"
Invoke-WebRequest "$base/checksums.txt" -OutFile "$env:TEMP\checksums.txt"
$want = (Select-String "$env:TEMP\checksums.txt" -Pattern ' mem_windows_amd64\.zip$').Line.Split(' ')[0]
if ((Get-FileHash "$env:TEMP\mem.zip" -Algorithm SHA256).Hash.ToLower() -ne $want) { throw "SHA-256 no coincide" }
Expand-Archive "$env:TEMP\mem.zip" -DestinationPath $dir -Force
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";$dir", "User")
```

Abre una terminal nueva y comprueba con `mem version`. Desde ahí, `mem update`
actualiza el binario.

Variables opcionales (Linux/macOS): `GOMEMORY_VERSION=vX.Y.Z` para fijar versión,
`GOMEMORY_BIN_DIR=/usr/local/bin` para elegir el destino. En Windows, para fijar
versión, cambia `latest/download` por `download/vX.Y.Z` en `$base`.

**Integridad de la descarga.** En Windows, los comandos de arriba comparan el
SHA-256 del zip con `checksums.txt` antes de extraerlo. El script de Linux/macOS
resuelve una sola vez la versión a un release estable `vX.Y.Z`, descarga el
archivo y `checksums.txt` de ese mismo release y comprueba el SHA-256 **antes**
de extraer. Se rechaza un
`checksums.txt` ausente, inválido, sin entrada exacta para el archivo o con
entradas duplicadas, y también una descarga cuyo binario esté vacío, sea un
enlace o no sea un ejecutable de la plataforma. Ante cualquier fallo, el binario
instalado antes sigue intacto: el nuevo se prepara junto al destino y se publica
en un solo paso. Linux/macOS necesitan `sha256sum` o `shasum`; sin ninguno, la
instalación se detiene. `checksums.txt` viene del mismo release: verifica la
integridad publicada, no es una firma independiente.

Desinstalar el binario: `curl -fsSL .../install.sh | bash -s -- --uninstall`. Solo
retira binarios que reconoce como de gomemory, sin ejecutarlos: un `mem` ajeno o un
enlace se conservan y se avisa de su ruta. En
Windows, borra `%LOCALAPPDATA%\Programs\gomemory` y quita esa carpeta del PATH
de usuario.

Tras instalar, sigue con **0.1 Registro global** (recomendado, sin pasos por proyecto)
o salta a la sección **4. Instalar en un proyecto** (el flujo clásico, todavía soportado).
Las secciones 1–3 son solo para compilar desde el fuente.

**La experiencia guiada principal está incluida en el binario Go.** Ejecuta
`mem install .` en una terminal interactiva para ver preguntas conectadas,
progreso y resultados por paso. No requiere Node.js ni npm.

### Asistente opcional en TypeScript

El repositorio incluye un [instalador de terminal en TypeScript](installer/README.md)
con selección de agentes y alcance, progreso y resumen de resultados. Requiere
Node.js 22.20 o superior y un binario compatible con `mem install --events`.
Por ahora se ejecuta desde el fuente; el paquete todavía no está publicado en npm.
La guía del instalador incluye instrucciones para usar el binario compilado local.

---

## 0.1 Registro global (recomendado — sin instalar por proyecto)

**Claude Code, Codex y OpenCode no necesitan `mem install` por repositorio**.
Con el binario `mem` en el PATH, un solo comando registra gomemory a nivel de
usuario, disponible automáticamente en cualquier proyecto:

```bash
mem setup-mcp --scope global
```

Sin `--agents`, el comando registra OpenCode, Claude Code, Codex y Antigravity CLI. Antigravity solo se registra si está instalado (el binario `agy` en el PATH o la carpeta `~/.gemini/config`); si no lo está, el comando lo indica y no crea nada en `~/.gemini`. Para elegir agentes, pásalos con `--agents`, por ejemplo `--agents claude,codex,opencode`. En Antigravity, gomemory escribe MCP, hooks y skills en `~/.gemini/config`, guarda antes una copia de cada archivo y reemplaza el grupo manual `gomemory-lifecycle` si lo tenías.

El resultado se presenta en tres paneles (Agentes, Integración y Habilidades) con los mismos símbolos de estado que `mem doctor`: `✓` hecho, `⚠` aviso, `✗` error y `○` informativo. Con `NO_COLOR` o con la salida redirigida, los símbolos salen sin color.

- Para Claude Code, este mismo comando también escribe los hooks del modo
  plan atómico determinista en `~/.claude/settings.json` (guard + entry +
  recordatorio de texto) — no es solo el registro del servidor MCP. Verifica
  la cobertura con `mem doctor` (sección **3. Verificar**) o consulta
  [`docs/AGENT-INTEGRATION.md`](docs/AGENT-INTEGRATION.md) para el detalle
  por canal.
- Para OpenCode, este mismo comando instala también el plugin
  (`~/.config/opencode/plugins/gomemory.ts`) además de registrar el MCP en
  `~/.config/opencode/opencode.json` — no hace falta un paso aparte.
- El store de memoria (`mem.db`) se crea solo, por proyecto, en el primer
  `mem save`/`mem mcp` — no hace falta `mem init` previo.
- La identidad de cada proyecto se deriva de su raíz de git (o del directorio
  actual si no hay `.git`), no del nombre de la carpeta — dos proyectos
  distintos nunca comparten memoria aunque se llamen igual.
- Si ya tenías un proyecto instalado a la manera antigua (`.memory/mem.db`
  dentro del repo), su historial se migra solo al primer uso, o de forma
  explícita con `mem migrate`.
- Cursor no tiene un mecanismo de registro MCP a nivel de usuario conocido:
  requiere `mem setup-mcp --scope project --agents cursor --target <dir>` por
  repositorio.
- El protocolo de memoria (cuándo guardar, buscar y cerrar sesión) no depende
  de ningún archivo del repositorio: el propio servidor `mem mcp` lo declara en
  `initialize.instructions`, en la descripción de cada tool, y embebido en la
  respuesta de `get_context` — funciona con solo este registro global, sin
  `mem install` (ver `docs/MEMORY-PROTOCOL.md`).
- `mem install` **no genera ningún archivo de instrucciones**. Las
  reglas de trabajo y la constitución se siembran como memorias, llegan solas en
  `get_context()` y se administran con `mem docs`.

Si `mem setup-mcp --scope global` reporta una colisión de nombre (ya existe
una entrada `gomemory` global de otra herramienta), resuélvela manualmente
antes de reintentar — gomemory nunca sobrescribe esa entrada en silencio.

---

## Prerrequisitos

| Recurso | Requerido | Notas |
|---------|-----------|-------|
| **Go** 1.27+ | Para compilar desde fuente | `go version` para verificar |
| **Git** | Para clonar el repo | `git --version` para verificar |
| CGO | No | `modernc.org/sqlite` = SQLite puro en Go |
| Dependencias runtime | No | Binario autocontenido (~16MB) |

---

## 1. Descargar

```bash
git clone https://github.com/Sayoner-000/gomemory.git
cd gomemory
```

---

## 2. Compilar

```bash
go build -o mem ./infrastructure/
```

Esto produce el binario `mem` en el directorio actual.

### Compilar para otra plataforma

```bash
# macOS Apple Silicon
GOOS=darwin  GOARCH=arm64 go build -o mem-darwin-arm64 ./infrastructure/

# macOS Intel
GOOS=darwin  GOARCH=amd64 go build -o mem-darwin-amd64 ./infrastructure/

# Linux
GOOS=linux   GOARCH=amd64 go build -o mem-linux-amd64 ./infrastructure/

# Windows
GOOS=windows GOARCH=amd64 go build -o mem-windows-amd64.exe ./infrastructure/
```

No se necesita toolchain adicional — el cross-compile funciona out of the box
porque todo el árbol de dependencias es Go puro.

---

## 3. Verificar

```bash
./mem --help
```

Deberías ver la lista de comandos disponibles.

```bash
go vet ./...
go test ./... -v
```

Todos los tests deben pasar.

Tras registrar gomemory (sección **0.1** o **4**), verifica la cobertura de
activación con:

```bash
mem doctor                 # reporte legible
mem doctor --json          # salida estable, para scripts
mem doctor --strict        # sale con código 1 si detecta problemas, incluido un fallo al comprobar el índice
```

Reporta cada canal (hooks, MCP, texto) como `ok`, `broken` o `not_applicable`
por agente y ámbito — es la forma más rápida de confirmar que la instalación
quedó completa sin tener que inspeccionar `~/.claude/settings.json` a mano.

---

## 4. Instalar en un proyecto (flujo clásico, opcional)

> Para Claude Code/Codex/OpenCode, la sección **0.1 Registro global** reemplaza
> este paso — regístralo una vez y listo para todos tus proyectos. Para
> Cursor, la sección 0.1 ya cubre el registro MCP por proyecto con
> `mem setup-mcp --scope project --agents cursor --target <dir>` — este paso (`mem install`) ya NO es necesario para ningún
> agente: es un pack opcional (binario copiado + configuración MCP + hooks +
> siembra de reglas y constitución) si lo prefieres sobre el registro MCP a secas.

```bash
# Desde el directorio de gomemory
./mem install /ruta/a/tu/proyecto
```

Esto crea automáticamente en el proyecto destino:

```
proyecto/
├── .memory/               # Estado por proyecto (gitignorado)
│   ├── settings.json
│   ├── context.md
│   └── backups/agent-files/   # Solo si había AGENTS.md/CLAUDE.md que retirar
├── opencode.json          # MCP para OpenCode
├── .mcp.json              # MCP para Claude
├── .cursor/mcp.json       # MCP para Cursor
├── .claude/               # Plugin, hooks y skills (incluye /constitution)
├── .opencode/commands/    # Comandos nativos (incluye constitution)
├── mem                    # Binario (gitignorado)
└── .gitignore
```

Y siembra en la memoria del proyecto las **reglas de trabajo** y la
**constitución**. No se genera `AGENTS.md`, `CLAUDE.md` ni
`speckit-constitution-gen.md`: el protocolo ya viaja en la respuesta
`initialize` del MCP, y duplicarlo en un archivo solo gastaba contexto. Si el
proyecto arrastra esos artefactos de una instalación anterior, la instalación
los retira — respaldando los archivos de instrucciones en
`.memory/backups/agent-files/` antes de borrarlos.

Windsurf y Cline dejaron de estar soportados en v2.38: gomemory ya no crea
`.windsurf/` ni `.cline/`. `mem uninstall` sigue retirando la entrada de
gomemory que una versión anterior les escribió.

Para poner las reglas de tu equipo:

```bash
./mem docs export rules -o reglas.md   # exportar las vigentes
# editar reglas.md
./mem docs import rules reglas.md      # aplicarlas
./mem docs list                        # ver el estado de cada documento
```

---

## 5. Plugins multi-agente

Los plugins inyectan memoria automáticamente en cada inferencia del agente,
sin necesidad de invocar herramientas MCP manualmente.

### OpenCode

```bash
./mem setup opencode
```

Instala en `~/.config/opencode/plugins/gomemory.ts` (archivo suelto — OpenCode
auto-descubre plugins ahí, sin subcarpeta) y registra el MCP en el
`opencode.json` del proyecto actual. Para registrar el MCP una sola vez para
todos tus proyectos, usa `mem setup-mcp --scope global --agents opencode`
en su lugar (ver sección **0.1**).

Funciona con OpenCode 1.x (1.17+) y 2.x con el mismo archivo. Si pasaste de
OpenCode 1.x a 2.x y aparece `Server plugin error … Plugin must export a
default definition with an id and an effect or setup function` para
`gomemory.ts`, reinstala con `mem setup-mcp --scope global --agents opencode`
y reinicia OpenCode. `mem doctor` muestra la versión detectada y el estado del
plugin. Si el error sale para otro plugin que no es `gomemory.ts`, ese plugin
es de otro proyecto y hay que actualizarlo allí.

**Qué hace**:
- Invoca `mem <cmd>` / `mem hook <evento>` como subproceso (sin servidor ni puerto)
- Crea sesión al iniciar, la cierra al terminar
- Inyecta el Memory Protocol en el system prompt
- Provee contexto de sesiones previas
- Entrega memoria al compresor, guarda el resumen y recupera estado después de compactar
- Captura aprendizajes estructurados al terminar subagentes

**Reinicia OpenCode** para activarlo.

### Claude Code

```bash
mem setup claude-code
```

Configura hooks portables en `.claude/settings.json` e instala el skill en
`.claude/plugins/gomemory/`. Los hooks son subcomandos del binario
(`mem hook <evento>`) — sin `bash`/`curl` ni servidor HTTP, y funcionan en Windows.

**Qué hace**:
- Crea sesión al iniciar (`SessionStart` → `mem hook session-start`)
- Cierra sesión al terminar (`SessionEnd` → `mem hook session-end`)
- Persiste el resumen y reinyecta memoria de sesión e índice del proyecto tras compactar
- Registra turnos, delegaciones y aprendizajes estructurados mediante hooks
- Skill de memoria siempre disponible

Los hooks referencian `mem` por PATH (o `${CLAUDE_PROJECT_DIR}/mem` como fallback
por-proyecto), nunca una ruta absoluta de máquina: la config es portable entre
equipos y SO.

**Reinicia Claude Code** para activarlo.

### Verificar instalación de plugins

```bash
# OpenCode
ls ~/.config/opencode/plugins/gomemory.ts
opencode debug config   # config resuelta (mergea scope global + proyecto)

# Claude Code
ls .claude/plugins/gomemory/scripts/
```

---

## 6. MCP Server

El servidor MCP expone la memoria como herramientas nativas para cualquier
agente compatible con el Model Context Protocol.

```bash
# Desde el directorio del proyecto
./mem mcp --root .
```

Herramientas MCP disponibles:

| Herramienta | Descripción |
|---|---|
| `save_memory` | Guardar aprendizaje, decisión, bugfix o patrón |
| `search_memories` | Buscar en la memoria del proyecto |
| `list_memories` | Listar memorias recientes |
| `get_memory` | Obtener una memoria por ID |
| `forget_memory` | Borrar una memoria por ID (irreversible) |
| `judge_memories` | Registrar veredicto imparcial entre dos memorias |
| `start_session` | Iniciar sesión de trabajo |
| `end_session` | Finalizar sesión con resumen |
| `save_session_summary` | Guardar un resumen compactado sin cerrar la sesión |
| `get_context` | Obtener contexto completo del proyecto |
| `get_plan_context` | Método de descomposición atómica + historial, para modo plan |
| `search_code` / `get_symbol` / `list_dependencies` / `graph_status` / `index_project` | Grafo de código propio del proyecto |
| `pack_build` / `pack_show` / `pack_compress` / `pack_stats` | Optimización de contexto (ContextPack) |
| `pack_retrieve` / `pack_savings` | Recuperar el original de una marca `⟦mem⟧ … ref=X` e informe de ahorro por compresor |
| `review_*` | Revisión adversarial por consenso, correcciones y veredicto final |
| `socratica_flow` | Refinamiento de prompts con aprobación explícita (`approve` → `ack` antes de ejecutar) |

El servidor publica 31 herramientas base. Si Octopus AAR está habilitado,
añade cuatro herramientas opcionales de enrutamiento y telemetría
(`octopus_route_task`, `octopus_route_plan`, `octopus_report`, `octopus_status`).

Configuración multi-agente automática:

```bash
# Configurar todos los agentes detectados
./mem setup-mcp --agents all

# O agentes específicos
./mem setup-mcp --agents opencode,claude,cursor,codex
```

---

## 7. Uso básico

```bash
# TUI interactiva
./mem

# Guardar una memoria
./mem save -t "API REST con Fiber" -y decision "Usamos Fiber por su rendimiento"

# Buscar en la memoria
./mem search "API"

# Sesión de trabajo
./mem session start
# ... trabajar ...
./mem session end -s "Implementé autenticación JWT"

# Contexto completo
./mem context --write    # genera .memory/context.md

# Cuánto ahorra gomemory al emitir contexto (datos medidos, no estimados)
./mem usage
```

Hay tres vías de ahorro distintas — no las confundas (cifras medidas el
2026-10-06; repítelas con los comandos indicados):

| Vía | Orden de magnitud | Cómo reproducirlo |
|---|---|---|
| Contexto emitido (`mem usage`) | ~84% en la sesión medida (432099 → 67495 tokens) | `mem usage` |
| Paquete acotado (`mem pack build`) | ~15–40% según la tarea (+5pp con grafo de código) | `mem pack build --json --task "…" --max-tokens 4000` |
| Motor nativo (`mem pack savings`) | json/listing/table 70–93% en bajo volumen; structural/prose ~0.3% (degrada intacto) | `mem pack savings` |
| Hook de salidas (opt-in) | Solo sobre ~2000 tokens con ganancia (p. ej. JSON de 60 elementos: 20k → ~1k) | `mem hook tool-output --enabled`, `mem doctor` |

`mem usage` = ahorro por **emisión** (dedup, presupuesto, modo índice);
`mem pack savings` = ahorro por **compresor**. Detalle en el manual (§10, §16, §19).

---

## 8. Actualizar

Desde v2.72.0, `mem` puede avisar en una terminal interactiva cuando hay una
versión estable más reciente. El aviso también puede llegar al agente al abrir
la sesión o al pedir contexto por MCP. La comprobación es en segundo plano y
no instala nada. Para desactivarla, usa `GOMEMORY_NO_UPDATE_CHECK=1`.

Si instalaste el binario (sección **0**), actualízalo desde los releases de
GitHub sin clonar ni compilar:

```bash
mem update --check   # muestra versión actual vs. disponible, sin instalar
mem update            # descarga e instala la última versión (o --version vX.Y.Z)
```

`mem update` reemplaza el binario actual en su propia ubicación. En Linux y
macOS prepara el binario nuevo completo junto al actual y lo publica con un único
renombrado: durante la actualización cualquier otra invocación encuentra la
versión anterior o la nueva, nunca un archivo ausente o a medio copiar, y un
fallo antes de publicar deja la anterior intacta. En Windows hace lo mismo; si
el binario que reemplaza está en ejecución, lo aparta como `mem.exe.old` (Windows
permite renombrar un ejecutable en uso, no sobrescribirlo) y la siguiente
actualización lo retira. Si instalaste
con `mem install` (pack por proyecto) o los plugins de la sección **5**,
reinstala tras actualizar solo si hubo cambios en esas partes:

```bash
./mem setup opencode
./mem setup claude-code
```

Si en cambio compilaste desde el fuente (secciones 1–2), el flujo sigue siendo
manual:

```bash
cd gomemory
git pull
go build -o mem ./infrastructure/
cp mem /ruta/a/tu/proyecto/mem
```

---

## Solución de problemas

### "command not found: go"

Instala Go desde [go.dev/dl](https://go.dev/dl/). Versión mínima: 1.27.

### "go: no such toolchain"

Actualiza Go a 1.27 o posterior siguiendo las instrucciones de [go.dev/dl](https://go.dev/dl/).

### "plugin not found after setup"

```bash
# Verificar que el plugin se instaló en el archivo correcto
ls ~/.config/opencode/plugins/gomemory.ts
ls .claude/plugins/gomemory/scripts/

# Reinstalar
./mem setup opencode
./mem setup claude-code

# ¿Olvidaste reiniciar el agente? Los plugins se cargan al arranque.
```

### El agente no muestra el servidor MCP

```bash
# El MCP va por stdio (sin servidor ni puerto): el agente lanza `mem mcp`
# como subproceso. Verifica que `mem` esté en el PATH y que la config del
# agente apunte a `mem mcp`.
which mem
mem doctor
```

---

## Más información

| Documento | Descripción |
|-----------|-------------|
| [`docs/architecture.md`](docs/architecture.md) | Arquitectura completa |
| [`docs/MEMORY-PROTOCOL.md`](docs/MEMORY-PROTOCOL.md) | Protocolo de memoria |
| [`docs/MANUAL.md`](docs/MANUAL.md) | Guía paso a paso |
| [`README.md`](README.md) | Features y descripción general |
