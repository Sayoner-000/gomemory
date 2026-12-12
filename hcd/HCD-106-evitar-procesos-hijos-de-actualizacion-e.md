# Evitar procesos hijos de actualización en MCP

ID: HCD-106
Tipo: fix
Carril: fast
Motivo: Regresión observada en CI Windows; cambio limitado al adaptador MCP

## Intención
Refrescar releases sin reinvocar el ejecutable ni retener el directorio del proyecto al llamar get_context

## Reproducción
En el PR #32, run `48987127682`, Windows falla al eliminar `TempDir` de `TestMCPGetContext_OchoSolapadasSinMezcla`, `TestMCP2026_ToolsListYGetContextSinInitialize` y otros fixtures que llaman `get_context`. Cuando vence la caché, la ruta ejecuta `os.Executable()` con el directorio temporal del proyecto; en pruebas resulta ser el binario de pruebas y no `mem`.

## Alcance
Incluido: `adapters/primary/cli/passive_update.go` refresca en una goroutine en el proceso MCP si el servidor tiene ambos puertos de release y caché cableados, sin iniciar hijos. Reutilizar el lock y el TTL de `adapters/primary/cli/cmd_update_check.go`. Mantener el aviso y el opt-out en los mismos canales. Constitución §18 y Playbook: prueba del cambio y del cableado de producción con puertos inyectables.
Excluido: cambiar checks, omitir Windows, cambiar el mecanismo CLI/hook, o alterar la configuración del agente.

## ¿Qué pasa si no lo hacemos?
MCP puede retener directorios de proyectos en Windows y el PR no puede pasar la protección de main.

## Alternativa más barata
Desactivar el aviso y el refresco en MCP evitaría la regresión, pero eliminaría una ruta solicitada en HCD-105.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Refrescar solo con puertos inyectados y sin hijos en `adapters/primary/cli/passive_update.go` → `go test -race ./adapters/primary/cli -run 'TestPassiveMCPUpdateNotice|TestMCPGetContext_OchoSolapadasSinMezcla|TestMCP2026_ToolsListYGetContextSinInitialize|TestHCD001FullDelivery|TestHCD002FullAndCompaction|TestArranqueRecortado_GetContextSoloSuprimeLoVisto|TestMCPContextLanguage'`.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-12 09:53 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run TestPassiveMCPUpdateNoticeRefreshUsesPorts` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/passive_update_mcp_test.go:18:5: undefined: mcpUpdateRefresh
      adapters/primary/cli/passive_update_mcp_test.go:24:13: undefined: mcpUpdateRefresh
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-12 09:53 -05:00 · tarea 1 · verde · vigente · `go test -race ./adapters/primary/cli -run 'TestPassive(CLI|MCP)UpdateNotice|TestMCPGetContext_OchoSolapadasSinMezcla|TestMCP2026_ToolsListYGetContextSinInitialize|TestHCD001FullDelivery|TestHCD002FullAndCompaction|TestArranqueRecortado_GetContextSoloSuprimeLoVisto|TestMCPContextLanguage'` (salida 0)
      ok  	mem/adapters/primary/cli	4.389s

## Siguiente
Cerrada con aprobación sobre la revisión da55387c75ee.
