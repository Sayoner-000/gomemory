# Temas de terminal

goMemory comparte la identidad de sus logos entre la consola, la TUI y los instaladores.

| Color | Valor |
| --- | --- |
| Abismo | `#061328` |
| Brillo | `#22e3f7` |
| Cian | `#06c1ee` |
| Azur | `#2c8ff0` |
| Índigo | `#3926e3` |
| Violeta | `#6b56d4` |

## Selección desde la TUI

Abre `mem tui`, pulsa `c` para Configuración y después `t` para cambiar entre **goMemory oscuro → goMemory claro → Matrix**. También puedes navegar hasta «Tema visual» y pulsar Enter. El cambio se aplica inmediatamente y se guarda en `.memory/settings.json` del proyecto; la elección guardada tiene prioridad sobre la variable de entorno en la TUI.

Matrix conserva la paleta verde original, incluidos los colores por tipo de memoria.

## Selección

```sh
GOMEMORY_THEME=dark mem tui
GOMEMORY_THEME=light mem tui
GOMEMORY_THEME=light mem help
GOMEMORY_THEME=matrix mem tui
```

Para guardar la elección en tu shell:

```sh
export GOMEMORY_THEME=dark
```

En PowerShell:

```powershell
$env:GOMEMORY_THEME = 'light'
mem tui
```

Con `auto`, o sin la variable, se consulta `COLORFGBG`: fondo 7 o 15 selecciona claro; cualquier otro valor selecciona oscuro. Si la terminal no proporciona esa pista, usa `dark` o `light` explícitamente.

El tema oscuro usa Abismo como fondo y Brillo/Cian para destacar acciones. El claro usa un fondo pálido y acentos Índigo/Violeta. Los colores auxiliares de texto y estado se ajustan al contraste de cada fondo.

La consola conserva el fondo de la terminal; la TUI dibuja el fondo del tema. Los banners y las animaciones respetan `NO_COLOR`, `TERM=dumb`, CI y la salida redirigida. El logo es la mascota de gomemory en medios bloques (`▀ ▄ █`), embebida desde `assets/terminal/`:

| Archivo | Cuándo se usa |
| --- | --- |
| `mascota-dark.ans`, `mascota-light.ans` | Terminales con color de 24 bits (`COLORTERM=truecolor`/`24bit`, Windows Terminal, iTerm2, WezTerm, VS Code, Ghostty) |
| `mascota-dark-256.ans`, `mascota-light-256.ans` | El resto, y `scripts/install.sh` |
| `mascota-dark-anim.ans`, `mascota-light-anim.ans` | Una vuelta de animación en `welcome` e `install`, solo con color de 24 bits y movimiento activo |

Los píxeles vacíos no llevan color, así que la mascota respeta el fondo de la terminal. El tema Matrix usa la versión oscura. La mascota se muestra desde 78 columnas; por debajo, o con `NO_COLOR` o `TERM=dumb`, solo aparece el encabezado de texto.

La paleta compartida vive en `assets/console-themes.json`. Define también los
colores de aviso/error. El instalador
TypeScript copia estos assets al compilar; la TUI utiliza los mismos roles.

## Símbolos de estado

Todas las validaciones de la consola y de la TUI usan el mismo juego de símbolos. Los define `adapters/primary/console` (`stateGlyph`, `Layout.Mark` y `Glyph`) y cada uno tiene un color fijo de la paleta:

| Símbolo | Estado | Color |
| --- | --- | --- |
| `✓` | Completado | Secundario |
| `✗` | Error | Error |
| `⚠` | Aviso | Aviso |
| `○` | Pendiente o informativo | Atenuado |
| `●` | En curso | Primario |
| `−` | Omitido | Atenuado |
| `▸` | Seleccionado | Primario |
| `⚑` | Marcado | Aviso |

`⚠` se escribe sin el selector de variante U+FE0F, para que ocupe una sola columna en cualquier terminal. Sin TTY, con `NO_COLOR` o con `TERM=dumb`, los símbolos salen sin color ni secuencias ANSI. La salida de terminal no usa emojis; `TestSinEmojis` lo comprueba en `cli`, `setup`, `console` y `tui`.

## Movimiento

```sh
mem --no-motion help
GOMEMORY_NO_MOTION=1 mem index
```

`GOMEMORY_REDUCED_MOTION=1` tiene el mismo efecto. Desactivar el movimiento
conserva el tema y los colores; `NO_COLOR` y `TERM=dumb` usan presentación plana.

Consulta [la evidencia TDD y el contrato visual](CLI-VISUAL-TDD.md) para reproducir
las comprobaciones de terminal, y [el instalador TypeScript](../installer/README.md)
para ejecutar la entrada opcional desde el repositorio.
