# Mascota del instalador y avisos de nuevas versiones de gomemory

ID: HCD-105
Tipo: feature
Carril: fast
Motivo: Cambio acotado con canales y compatibilidad definidos en la revisión del plan

## Intención
Sustituir el logo braille y anunciar releases estables en la CLI humana y MCP, sin bloquear ni actualizar automáticamente


## Alcance
Incluido: portar los recursos del parche revisado y reemplazar la marca braille en la consola Go y los instaladores Bash y TypeScript. Go anima una vuelta solo en bienvenida/instalación interactiva con color de 24 bits y movimiento permitido; Bash y TypeScript muestran una imagen estática. Documentar variantes y controles en la guía de instalación. Extender la caché de release estable de la especificación 034 a la CLI humana (`stderr`) y a `get_context` en MCP, respetando los controles existentes y reutilizando el aviso por versión/sesión del hook. Validar con PTY y transporte MCP real en memoria.
Excluido: actualizar automáticamente, reescribir protocolos de hooks, modificar Pi, publicar o instalar sobre la configuración real del usuario.

Referencias: Pi HCD-119 ofrece una mascota estática adaptada al tema; gomemory mantiene las variantes y el movimiento acotado del parche. Constitución §18 (artefacto HCD único) y Playbook (capas y evidencia): persiste la caché existente, la comparación permanece en el caso de uso y cada adaptador decide cómo presentar.

## ¿Qué pasa si no lo hacemos?
Se conserva el logo anterior y los usuarios sin hook de arranque deben comprobar las releases manualmente.

## Alternativa más barata
Cambiar solo el banner Go y documentar `mem update --check`; dejaría el bootstrap con Braille y sin avisos en los canales solicitados.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Portar el recurso y el renderizador de la mascota Go → `go test ./adapters/primary/console -run 'TestMascot|TestBrand'`
- [x] 2. Alinear los bootstraps Bash y TypeScript con los recursos → `bash -n scripts/install.sh && go test ./adapters/primary/console -run TestPortableInstallersUseCurrentTerminalMark && npm --prefix installer test`
- [x] 3. Documentar la mascota y sus controles en `installer/README.md` → la guía distingue arte estático de animado y explica los controles del terminal.
- [x] 4. Emitir el aviso en la CLI humana → `go test ./adapters/primary/cli -run TestPassiveCLIUpdateNotice`
- [x] 5. Entregar el aviso por MCP una vez por sesión → `go test ./adapters/primary/cli -run 'TestPassiveMCPUpdateNotice|TestRenderSessionStart'`
- [x] 6. Verificar la CLI e instalación empaquetadas en PTY → ejecutar `scripts/visual-smoke.py` con el binario compilado y el instalador TypeScript.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-12 09:23 -05:00 · tarea 1 · falló · caducada · `go test ./adapters/primary/console -run TestMascot|TestBrand` (salida 127)
      sh: TestBrand: command not found
      # mem/adapters/primary/console [mem/adapters/primary/console.test]
      adapters/primary/console/mascot_test.go:24:76: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:25:98: undefined: assets.MascotLight
      adapters/primary/console/mascot_test.go:26:69: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:27:30: undefined: assets.MascotDark256
      adapters/primary/console/mascot_test.go:28:70: undefined: assets.MascotLight256
      adapters/primary/console/mascot_test.go:29:108: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:33:24: undefined: mascot
      adapters/primary/console/mascot_test.go:42:58: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:42:86: undefined: assets.MascotLight
      adapters/primary/console/mascot_test.go:52:30: undefined: assets.MascotDark256
      adapters/primary/console/mascot_test.go:52:30: too many errors
- 2026-12-12 09:23 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/console -run 'TestMascot|TestBrand'` (salida 1)
      # mem/adapters/primary/console [mem/adapters/primary/console.test]
      adapters/primary/console/mascot_test.go:24:76: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:25:98: undefined: assets.MascotLight
      adapters/primary/console/mascot_test.go:26:69: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:27:30: undefined: assets.MascotDark256
      adapters/primary/console/mascot_test.go:28:70: undefined: assets.MascotLight256
      adapters/primary/console/mascot_test.go:29:108: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:33:24: undefined: mascot
      adapters/primary/console/mascot_test.go:42:58: undefined: assets.MascotDark
      adapters/primary/console/mascot_test.go:42:86: undefined: assets.MascotLight
      adapters/primary/console/mascot_test.go:52:30: undefined: assets.MascotDark256
      adapters/primary/console/mascot_test.go:52:30: too many errors
      FAIL	mem/adapters/primary/console [build failed]
      FAIL
- 2026-12-12 09:23 -05:00 · tarea 1 · falló · caducada · `go test ./adapters/primary/console -run 'TestMascot|TestBrand'` (salida 1)
      # mem/assets
      assets/terminal.go:15:1: syntax error: unexpected keyword var, expected name
      assets/terminal.go:17:3: misplaced go:embed directive
      assets/terminal.go:19:4: misplaced go:embed directive
      assets/terminal.go:21:4: misplaced go:embed directive
      assets/terminal.go:23:4: misplaced go:embed directive
      assets/terminal.go:25:4: misplaced go:embed directive
      assets/terminal.go:27:4: misplaced go:embed directive
      FAIL	mem/adapters/primary/console [build failed]
      FAIL
- 2026-12-12 09:23 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/console -run 'TestMascot|TestBrand'` (salida 0)
      ok  	mem/adapters/primary/console	0.261s
- 2026-12-12 09:23 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/console -run TestPortableInstallersUseCurrentTerminalMark` (salida 1)
      --- FAIL: TestPortableInstallersUseCurrentTerminalMark (0.00s)
          identity_assets_test.go:19: ../../../scripts/install.sh conserva una marca diferente
          identity_assets_test.go:19: ../../../scripts/install.sh conserva una marca diferente
      FAIL
      FAIL	mem/adapters/primary/console	0.190s
      FAIL
- 2026-12-12 09:23 -05:00 · tarea 2 · verde · caducada · `bash -n scripts/install.sh && go test ./adapters/primary/console -run TestPortableInstallersUseCurrentTerminalMark && npm --prefix installer test` (salida 0)
      ✔ checksum exige una sola entrada de 64 hex y admite mayúsculas (0.102041ms)
      ✔ opciones conservan rutas con espacios y validan antes de escribir (0.646084ms)
      ✔ NDJSON tolera chunks y Unicode, mantiene avisos y exige cierre (0.896833ms)
      ✔ un proceso fallido y un aviso nunca se anuncian como éxito (0.100333ms)
      ✔ el resultado final no puede ocultar avisos previos (0.065375ms)
      ✔ un cierre fail no puede devolver éxito aunque el proceso termine en cero (0.054708ms)
      ✔ sin agentes se expresa explícitamente sin activar autodetección (0.07075ms)
      ✔ CI y pipes no preguntan, NO_COLOR y movimiento son independientes (0.094125ms)
      ✔ NDJSON falla cerrado ante líneas en blanco igual que Go (0.142958ms)
      ✔ mascota fiel al asset compartido, por tema y profundidad de color (1.771542ms)
      ✔ la revelación sin movimiento preserva el texto completo de inmediato (0.334708ms)
      ✔ C-002: mismos casos de resolución de tema que Go (0.412083ms)
      ℹ tests 24
      ℹ suites 0
      ℹ pass 24
      ℹ fail 0
      ℹ cancelled 0
      ℹ skipped 0
      ℹ todo 0
      ℹ duration_ms 569.236166
- 2026-12-12 09:24 -05:00 · tarea 3 · verde · caducada · `git diff --check && git diff --exit-code -- docs/release_gomemory_notes.md >/dev/null; test -f installer/README.md` (salida 0)
- 2026-12-12 09:25 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli -run TestPassiveCLIUpdateNotice` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/passive_update_test.go:34:79: unknown field cache in struct literal of type lifecycleUpdateRepoStub
      adapters/primary/cli/passive_update_test.go:37:4: undefined: passiveCLIUpdateNotice
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-12 09:26 -05:00 · tarea 4 · falló · caducada · `go test ./adapters/primary/cli -run TestPassiveCLIUpdateNotice` (salida 1)
      # mem/adapters/primary/cli
      adapters/primary/cli/passive_update.go:17:2: no required module provides package golang.org/x/term; to add it:
      	go get golang.org/x/term
      FAIL	mem/adapters/primary/cli [setup failed]
      FAIL
- 2026-12-12 09:26 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run TestPassiveCLIUpdateNotice` (salida 0)
      ok  	mem/adapters/primary/cli	0.387s
- 2026-12-12 09:27 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli -run TestPassiveMCPUpdateNotice` (salida 1)
              HCD: antes de cambiar código, ejecuta `mem hcd show --json`. Si no hay unidad activa, propón a la persona tipo, carril y título (skill hcd) y espera su confirmación; si la descarta, sigue sin unidad. Si hay unidad activa, sigue su next_action.
              JUEZ IMPARCIAL: si dos memorias se contradicen, no asumas que gana la más reciente: verifícalo en el código actual y registra el veredicto con judge_memories, explicando qué verificaste.
              PRIVACIDAD: envuelve secretos, tokens o credenciales en ; nunca se persisten.
              IMPORTANTE — no confundir sistemas: la memoria persistente de este proyecto son las tools MCP de gomemory. El sistema nativo del harness (MEMORY.md bajo ~/.claude/projects/.../memory/) no aplica: no lo consultes ni escribas en él.
              GRAFO DE CÓDIGO EXTERNO: Cuando el servidor MCP de CodeGraph (`codegraph_explore`) esté conectado en la sesión, úsalo ANTES de Grep/Read/Glob para preguntas estructurales: quién llama a qué, trazas de ejecución, impacto de un cambio, arquitectura o módulos. Grep y Read quedan para texto literal, comentarios, configuración o leer las líneas exactas ya localizadas por el grafo. Para entregar un plan usa el árbol de tareas atómicas; lo que descubras con el grafo alimenta sus hojas.
              HERRAMIENTAS NATIVAS, NO SHELL: no leas, busques ni edites código con la consola (cat, sed, head, tail, awk, grep -r, rg, find, python -c). Para leer un archivo usa la herramienta nativa (Read; read en OpenCode); para entender o localizar código, codegraph_explore o search_code/get_symbol de gomemory; para texto que el grafo no cubre, Grep/Glob nativos; para editar, Edit/Write. Vale también para código de otros repositorios fuera de este proyecto. El hook de gomemory bloquea esos comandos y te dice qué usar; si no hay herramienta nativa (Codex), solo avisa.
              # Contexto de prueba
      FAIL
      FAIL	mem/adapters/primary/cli	0.412s
      FAIL
- 2026-12-12 09:28 -05:00 · tarea 5 · falló · caducada · `go test ./adapters/primary/cli -run 'TestPassiveMCPUpdateNotice|TestRenderSessionStart'` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/cmd_hook.go:15:2: "time" imported and not used
      adapters/primary/cli/cmd_hook.go:24:2: "mem/version" imported and not used
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-12 09:28 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run 'TestPassiveMCPUpdateNotice|TestRenderSessionStart'` (salida 0)
      ok  	mem/adapters/primary/cli	0.340s
- 2026-12-12 09:28 -05:00 · tarea 6 · rojo observado · caducada · `python3 scripts/visual-smoke.py "$(command -v mem)" --installer installer/dist/cli.js` (salida 1)
      imize             Optimizar relaciones, grafos e índices              │\n╰──────────────────────────────────────────────────────────────────────────────╯\n\n╭─ Sistema ────────────────────────────────────────────────────────────────────╮\n│ mem project              Proyecto actual y su base                           │\n│ mem tui                  Abrir la interfaz TUI                               │\n│ mem octopus              Enrutar trabajo: inline o delegar                   │\n│ mem mcp                  Servidor MCP para agentes                           │\n│ mem hook                 Entrada de hooks de agentes (uso interno)           │\n│ mem version              Versión instalada                                   │\n╰──────────────────────────────────────────────────────────────────────────────╯\n\n╭─ Opciones ───────────────────────────────────────────────────────────────────╮\n│ mem --no-motion <cmd>    Sin animaciones (conserva los colores)              │\n│ --json                   Salida legible por máquina donde aplique            │\n╰──────────────────────────────────────────────────────────────────────────────╯\n\n→ Usa mem help <comando> para ver flags y ejemplos\n')
- 2026-12-12 09:28 -05:00 · tarea 6 · falló · caducada · `tmp=$(mktemp -d) && trap 'rm -rf "$tmp"' EXIT && go build -o "$tmp/mem" ./infrastructure && python3 scripts/visual-smoke.py "$tmp/mem" --installer installer/dist/cli.js` (salida 1)
      ✓ PTY dark 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ Aviso de release en la PTY humana · opt-out, stderr redirigido y JSON intactos
      ✓ mem install nativo en PTY · PATH sin Node/npm · recorrido visual en el binario
      Traceback (most recent call last):
        File "/Users/josegomezj/home/rcw/gomemory/scripts/visual-smoke.py", line 188, in <module>
          main()
        File "/Users/josegomezj/home/rcw/gomemory/scripts/visual-smoke.py", line 150, in main
          interactive = terminal([str(local_binary), "install", str(project)], project, animated_env, 80,
        File "/Users/josegomezj/home/rcw/gomemory/scripts/visual-smoke.py", line 56, in terminal
          raise AssertionError(f"terminal bloqueada: {command}")
      AssertionError: terminal bloqueada: ['/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/gomemory-visual-dbdx3e2v/bin/mem', 'install', '/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/gomemory-visual-dbdx3e2v/mi proyecto']
- 2026-12-12 09:30 -05:00 · tarea 6 · falló · caducada · `tmp=$(mktemp -d) && trap 'rm -rf "$tmp"' EXIT && go build -o "$tmp/mem" ./infrastructure && python3 scripts/visual-smoke.py "$tmp/mem" --installer installer/dist/cli.js` (salida 1)
      ✓ PTY dark 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ Aviso de release en la PTY humana · opt-out, stderr redirigido y JSON intactos
      ✓ mem install nativo en PTY · PATH sin Node/npm · recorrido visual en el binario
      Traceback (most recent call last):
        File "/Users/josegomezj/home/rcw/gomemory/scripts/visual-smoke.py", line 190, in <module>
          main()
        File "/Users/josegomezj/home/rcw/gomemory/scripts/visual-smoke.py", line 153, in main
          interactive = terminal([str(local_binary), "install", str(project)], project, native_env, 80,
        File "/Users/josegomezj/home/rcw/gomemory/scripts/visual-smoke.py", line 56, in terminal
          raise AssertionError(f"terminal bloqueada: {command}")
      AssertionError: terminal bloqueada: ['/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/gomemory-visual-y17dts7j/bin/mem', 'install', '/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/gomemory-visual-y17dts7j/mi proyecto']
- 2026-12-12 09:30 -05:00 · tarea 6 · falló · caducada · `tmp=$(mktemp -d) && trap 'rm -rf "$tmp"' EXIT && go build -o "$tmp/mem" ./infrastructure && python3 scripts/visual-smoke.py "$tmp/mem" --installer installer/dist/cli.js` (salida 1)
      s/34/jwxjynms09b21_4rb72hqxk80000gn/T/gomemory-visual-ld1oho_a/mi proyecto']; esperando '¿Alcance'; salida '\r\n              ▄▄▄▀██          \r\n           ▄▀▀▀▀██▀           \r\n        ▄▄▀▀▀████▀▀█          \r\n       ███████████████        \r\n    ▄▄▀▀██▀██████████▀█▄      \r\n    ████▀█████████████▀█      \r\n   █▀▀██▀▀▀██████▀▀▀███▀█     goMemory › Memoria persistente\r\n  ██▀▀█████████████████▀██    \r\n  ███████▀▀███████▀▀██▀███    Para agentes de código\r\n  ▀█▀██▀████▀▀▀▀███▀▀▀▀██▀    \r\n   ▀███▀▀▀████████▀▀████      \r\n      ████████████████        \r\n                              \r\n      ▄▄▄▄███████████▄▄       \r\n      ▀▀▀███████████▀▀        \r\n\r\n◆ goMemory 2.71.2 › install\r\n────────────────────────────────────────────────────────────────────────────────\r\n\r\n\r◆ ¿Qué agentes quieres conectar? · 0 de 5 seleccionados\r\n│  ▸ [ ] Claude Code\r\n│    [ ] Codex\r\n│    [ ] OpenCode         detectado\r\n│    [ ] Antigravity CLI\r\n│    [ ] Cursor\r\n│\r\n│    ↑/↓ mover • espacio marcar • enter confirmar • esc cancelar\r◇ ¿Qué agentes quieres conectar?\r\n│    \r\n\r◆ ¿Qué idioma prefieres para gomemory? / Which language do you prefer?\r\n│  ▸ Español neutral (recomendado)\r\n│    English\r\n│\r\n│    ↑/↓ mover • enter elegir • esc cancelar'
- 2026-12-12 09:31 -05:00 · tarea 6 · verde · caducada · `tmp=$(mktemp -d) && trap 'rm -rf "$tmp"' EXIT && go build -o "$tmp/mem" ./infrastructure && python3 scripts/visual-smoke.py "$tmp/mem" --installer installer/dist/cli.js` (salida 0)
      ✓ PTY dark 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ Aviso de release en la PTY humana · opt-out, stderr redirigido y JSON intactos
      ✓ mem install nativo en PTY · PATH sin Node/npm · recorrido visual en el binario
      ✓ Preguntas reales con teclado · confirmación · Esc cancela sin escribir
      ✓ Instalación global con ruta larga · mensajes dentro del ancho de terminal
      ✓ Instalación nativa real NDJSON · sin agentes · error de destino
      ✓ Instalador TypeScript real → motor Go · reinstalación sin prompts
- 2026-12-12 09:33 -05:00 · tarea 3 · verde · caducada · `git diff --check -- installer/README.md docs/CONSOLE-THEMES.md docs/CLI-VISUAL-TDD.md CHANGELOG.md && ! git diff --quiet -- installer/README.md` (salida 0)
- 2026-12-12 09:33 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/console -run 'TestMascot|TestBrand'` (salida 0)
      ok  	mem/adapters/primary/console	0.240s
- 2026-12-12 09:33 -05:00 · tarea 2 · verde · caducada · `bash -n scripts/install.sh && go test ./adapters/primary/console -run TestPortableInstallersUseCurrentTerminalMark && npm --prefix installer test` (salida 0)
      ✔ checksum exige una sola entrada de 64 hex y admite mayúsculas (0.111375ms)
      ✔ opciones conservan rutas con espacios y validan antes de escribir (0.894666ms)
      ✔ NDJSON tolera chunks y Unicode, mantiene avisos y exige cierre (0.584875ms)
      ✔ un proceso fallido y un aviso nunca se anuncian como éxito (0.08875ms)
      ✔ el resultado final no puede ocultar avisos previos (0.181042ms)
      ✔ un cierre fail no puede devolver éxito aunque el proceso termine en cero (0.178917ms)
      ✔ sin agentes se expresa explícitamente sin activar autodetección (0.153333ms)
      ✔ CI y pipes no preguntan, NO_COLOR y movimiento son independientes (0.253458ms)
      ✔ NDJSON falla cerrado ante líneas en blanco igual que Go (0.18375ms)
      ✔ mascota fiel al asset compartido, por tema y profundidad de color (2.51575ms)
      ✔ la revelación sin movimiento preserva el texto completo de inmediato (0.639042ms)
      ✔ C-002: mismos casos de resolución de tema que Go (0.639958ms)
      ℹ tests 24
      ℹ suites 0
      ℹ pass 24
      ℹ fail 0
      ℹ cancelled 0
      ℹ skipped 0
      ℹ todo 0
      ℹ duration_ms 573.904791
- 2026-12-12 09:33 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run TestPassiveCLIUpdateNotice` (salida 0)
      ok  	mem/adapters/primary/cli	0.284s
- 2026-12-12 09:33 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -run 'TestPassiveMCPUpdateNotice|TestRenderSessionStart'` (salida 0)
      ok  	mem/adapters/primary/cli	0.279s
- 2026-12-12 09:33 -05:00 · tarea 6 · verde · caducada · `tmp=$(mktemp -d) && trap 'rm -rf "$tmp"' EXIT && go build -o "$tmp/mem" ./infrastructure && python3 scripts/visual-smoke.py "$tmp/mem" --installer installer/dist/cli.js` (salida 0)
      ✓ PTY dark 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ Aviso de release en la PTY humana · opt-out, stderr redirigido y JSON intactos
      ✓ mem install nativo en PTY · PATH sin Node/npm · recorrido visual en el binario
      ✓ Preguntas reales con teclado · confirmación · Esc cancela sin escribir
      ✓ Instalación global con ruta larga · mensajes dentro del ancho de terminal
      ✓ Instalación nativa real NDJSON · sin agentes · error de destino
      ✓ Instalador TypeScript real → motor Go · reinstalación sin prompts
- 2026-12-12 09:37 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/console -run 'TestMascot|TestBrand'` (salida 0)
      ok  	mem/adapters/primary/console	(cached)
- 2026-12-12 09:37 -05:00 · tarea 2 · verde · vigente · `bash -n scripts/install.sh && go test ./adapters/primary/console -run TestPortableInstallersUseCurrentTerminalMark && npm --prefix installer test` (salida 0)
      ✔ checksum exige una sola entrada de 64 hex y admite mayúsculas (0.283459ms)
      ✔ opciones conservan rutas con espacios y validan antes de escribir (1.657583ms)
      ✔ NDJSON tolera chunks y Unicode, mantiene avisos y exige cierre (0.610667ms)
      ✔ un proceso fallido y un aviso nunca se anuncian como éxito (0.119125ms)
      ✔ el resultado final no puede ocultar avisos previos (0.072208ms)
      ✔ un cierre fail no puede devolver éxito aunque el proceso termine en cero (0.057875ms)
      ✔ sin agentes se expresa explícitamente sin activar autodetección (0.203542ms)
      ✔ CI y pipes no preguntan, NO_COLOR y movimiento son independientes (0.233541ms)
      ✔ NDJSON falla cerrado ante líneas en blanco igual que Go (0.3855ms)
      ✔ mascota fiel al asset compartido, por tema y profundidad de color (2.862916ms)
      ✔ la revelación sin movimiento preserva el texto completo de inmediato (1.198791ms)
      ✔ C-002: mismos casos de resolución de tema que Go (0.732417ms)
      ℹ tests 24
      ℹ suites 0
      ℹ pass 24
      ℹ fail 0
      ℹ cancelled 0
      ℹ skipped 0
      ℹ todo 0
      ℹ duration_ms 569.3345
- 2026-12-12 09:37 -05:00 · tarea 3 · verde · vigente · `git diff --check -- installer/README.md docs/CONSOLE-THEMES.md docs/CLI-VISUAL-TDD.md CHANGELOG.md && ! git diff --quiet -- installer/README.md` (salida 0)
- 2026-12-12 09:37 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -run TestPassiveCLIUpdateNotice` (salida 0)
      ok  	mem/adapters/primary/cli	(cached)
- 2026-12-12 09:37 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli -run 'TestPassiveMCPUpdateNotice|TestRenderSessionStart'` (salida 0)
      ok  	mem/adapters/primary/cli	(cached)
- 2026-12-12 09:37 -05:00 · tarea 6 · verde · vigente · `tmp=$(mktemp -d) && trap 'rm -rf "$tmp"' EXIT && go build -o "$tmp/mem" ./infrastructure && python3 scripts/visual-smoke.py "$tmp/mem" --installer installer/dist/cli.js` (salida 0)
      ✓ PTY dark 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY dark 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY light 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 40 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 80 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ PTY matrix 120 columnas · help/list/search/usage/settings/doctor + JSON
      ✓ Aviso de release en la PTY humana · opt-out, stderr redirigido y JSON intactos
      ✓ mem install nativo en PTY · PATH sin Node/npm · recorrido visual en el binario
      ✓ Preguntas reales con teclado · confirmación · Esc cancela sin escribir
      ✓ Instalación global con ruta larga · mensajes dentro del ancho de terminal
      ✓ Instalación nativa real NDJSON · sin agentes · error de destino
      ✓ Instalador TypeScript real → motor Go · reinstalación sin prompts

## Siguiente
Cerrada con aprobación sobre la revisión 031c44491e93.
