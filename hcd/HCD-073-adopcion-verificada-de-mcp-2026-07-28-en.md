# Adopción verificada de MCP 2026-07-28 en el servidor gomemory

ID: HCD-073
Tipo: technical
Carril: full
Motivo: Contrato público MCP con varias decisiones abiertas que se afectan entre sí (versiones anunciadas, cacheScope de recursos con memoria del proyecto, capacidad logging obsoleta)

## Intención
Que gomemory sirva la revisión MCP 2026-07-28 (stateless: server/discover y _meta por solicitud) con cobertura de contrato, telemetría correcta y sin anunciar capacidades obsoletas ni marcar como públicos datos del proyecto, manteniendo compatibles los clientes con initialize (2024-11-05..2025-11-25)


## Contexto y evidencia (2026-12-01, `mem` 2.61.2, go-sdk v1.8.0)

Sonda real por stdio contra `mem mcp`:

- `initialize` con 2024-11-05 y 2025-11-25 negocia esa misma versión; con 2026-07-28 baja a 2025-11-25 (correcto: 2026-07-28 no usa `initialize`).
- `server/discover` con `_meta` `io.modelcontextprotocol/protocolVersion=2026-07-28` y `clientCapabilities` devuelve `supportedVersions` [2026-07-28, 2025-11-25, 2025-06-18, 2025-03-26, 2024-11-05], las `instructions`, `ttlMs: 0`, `cacheScope: "public"` y `capabilities.logging: {}`.
- `tools/list` sin `initialize` devuelve 37 tools con Octopus activo en este proyecto (4 `octopus_*`); son las de `domain.MCPToolsFor(true)`; sin Octopus serían 33 (`domain.MCPAllTools`).
- La especificación 2026-07-28 (https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/caching, «Cache Scope Field») define `"public"` como «The response does not contain user-specific data. Any client, shared gateway, or caching proxy MAY store…». `resources/read` de `mem://context` y `mem://memory/{id}` (`registerResources`, `adapters/primary/cli/cmd_mcp.go:660-709`) devuelve memoria del proyecto: hoy se publica como `public`.
- Logging queda obsoleto en 2026-07-28; gomemory no emite logs MCP (sin `LoggingHandler` ni `Log` en el código), pero el SDK anuncia la capacidad.
- Los únicos literales de versión (`"2024-11-05"`) están en 5 tests de contrato/integración; la ruta 2026-07-28 no tiene cobertura.
- gomemory no depende de la sesión MCP (`ServerSession`, `InitializedHandler`, Roots, Sampling): su sesión de memoria es propia (`adapters/secondary/persistence/session.go`).

Historial: `mem hcd history` sobre MCP y `cmd_mcp.go` no muestra unidades que decidieran la versión del protocolo. Memoria 2179 (actualización a go-sdk v1.8.0, nov 2026) registró «sin cambios de API para el uso por stdio»; esta unidad no la contradice, la completa con la verificación de la ruta 2026-07-28.

Normas (Constitución Técnica 2.2.1 servida por `mem constitution`): §0 Cadencia — «No adoptar versiones alpha, beta, milestone, release candidate, early access o preview en producción» y «Un proyecto existente actualiza dependencias mediante un cambio separado» (go-sdk `v1.9.0-pre.1`, publicado como pre-release en https://github.com/modelcontextprotocol/go-sdk/releases, queda fuera); §1.2 Go — «Se prefiere biblioteca estándar antes de agregar una dependencia» (no se añade ninguna). Playbook HCD-FLOW-01 (carril por riesgo de contrato público) y HCD-FLOW-02 (aclarar antes de inferir).

## Alcance
Incluido: tests de contrato de la ruta 2026-07-28 (`server/discover`, `tools/list`, `tools/call`, `resources/read` con `_meta` por solicitud, sin `initialize`) y de la convivencia con `initialize` 2024-11-05..2025-11-25; `cacheScope: "private"` en todos los resultados cacheables (`server/discover`, listas y `resources/read`) mediante un único `ServerOptions.SetCacheable` en `newMCPServer`, con `ttlMs: 0` (Q3); comprobación de que los middlewares de huella y de uso (`newMCPServer`) cuentan las llamadas stateless; retirar la capacidad `logging` del anuncio con `ServerOptions.Capabilities` (Q1); fijar en tests las cinco versiones anunciadas, sin `SupportedProtocolVersions` (Q2); nota en CHANGELOG.
Excluido: actualizar go-sdk (v1.9.0 solo existe como pre-release); transporte HTTP/SSE (gomemory solo sirve stdio); MRTR, `subscriptions/listen`, elicitation y demás capacidades nuevas que gomemory no necesita; cambios en las tools, sus esquemas o el texto de `instructions`; cambios en la configuración de los clientes (Claude Code, Codex, OpenCode, Pi, agy).

## ¿Qué pasa si no lo hacemos?
El servidor seguiría atendiendo 2026-07-28 (lo hace el SDK), pero sin ningún test que lo proteja: una actualización del SDK o un cambio en `newMCPServer` podría romper la ruta stateless sin que CI lo note, y los clientes que ya la negocien perderían gomemory en silencio. Además, la memoria del proyecto seguiría marcada como cacheable por cualquier pasarela o proxy compartido (`cacheScope: "public"`), contra la definición de la especificación; el riesgo práctico hoy es bajo (stdio local, `ttlMs: 0`), pero crece en cuanto un cliente o una pasarela respete la pista de caché.

## Alternativa más barata
Solo añadir los tests de contrato de la ruta 2026-07-28 y no tocar código. Cubre la regresión, pero deja la memoria del proyecto anunciada como `public` y la capacidad `logging` obsoleta. La diferencia de coste con el alcance propuesto es pequeña (un `SetCacheable` y, según Q1, una opción de capacidades), por eso se propone el alcance completo.

## Historias
### US1. Clientes MCP 2026-07-28 usan gomemory sin `initialize`
Como agente que negocia MCP 2026-07-28, quiero descubrir el servidor y llamar sus tools y recursos con `_meta` por solicitud, para usar gomemory sin el handshake heredado.
- C-01: Dado `mem mcp` por stdio, cuando un cliente envía `server/discover` con `protocolVersion` 2026-07-28 y `clientCapabilities`, entonces la respuesta incluye 2026-07-28 en `supportedVersions` y las `instructions` del protocolo de memoria.
- C-02: Dado el mismo servidor sin `initialize` y con Octopus fijado por el test (encendido y apagado), cuando el cliente llama `tools/list` y `tools/call` de `get_context` con `_meta` 2026-07-28, entonces los nombres de la lista son exactamente `domain.MCPToolsFor(octopusEnabled)` y `get_context` devuelve un resultado sin error.
- C-03: Dado un cliente que llama `tools/call` de `get_memory` (tool que no está en `selfReportingTools`), cuando la misma llamada se hace por la ruta 2026-07-28 y por la ruta con `initialize`, entonces el middleware de uso registra en ambas la misma operación (`domain.OpGetMemory`) con los mismos tokens raw y emitidos (`recordUsage` convierte con `TokenCounter`) y el middleware de huella (`footprintAdd`) suma en ambas los mismos bytes del resultado.

### US2. Clientes heredados siguen funcionando
Como agente que aún usa `initialize`, quiero negociar 2024-11-05 a 2025-11-25 como hoy, para no perder gomemory al adoptar la revisión nueva.
- C-04: Dado `mem mcp`, cuando un cliente envía `initialize` con 2024-11-05, 2025-03-26, 2025-06-18 o 2025-11-25, entonces recibe esa misma `protocolVersion` y las mismas capacidades de tools y resources que antes del cambio.

### US3. La memoria del proyecto no se anuncia como cacheable públicamente
Como dueño de la memoria del proyecto, quiero que los resultados con datos del proyecto se marquen como privados, para que ninguna pasarela o caché compartida los almacene.
- C-05: Dado un cliente 2026-07-28, cuando lee `mem://context` o `mem://memory/{id}` con `resources/read`, entonces el resultado lleva `cacheScope: "private"`.
- C-06: Dado un cliente 2026-07-28, cuando consulta `server/discover`, `tools/list`, `resources/list` o `resources/templates/list`, entonces el resultado lleva `cacheScope: "private"` y `ttlMs: 0` (Q3).

### US4. El servidor no anuncia capacidades obsoletas que no usa
Como cliente 2026-07-28, quiero que gomemory anuncie solo capacidades vigentes que implementa, para no depender de funciones en retirada.
- C-07: Dado `server/discover` o `initialize`, cuando el servidor anuncia capacidades, entonces `capabilities` no incluye `logging` y siguen presentes `tools` y `resources` con `listChanged: true` (Q1); `supportedVersions` es exactamente [2026-07-28, 2025-11-25, 2025-06-18, 2025-03-26, 2024-11-05] (Q2).
- C-08: Dado un cliente con `initialize` 2024-11-05 tras retirar `logging`, cuando envía `logging/setLevel`, entonces recibe una respuesta de éxito vacía (`{}`, comportamiento de go-sdk v1.8.0), la sesión no se cierra y la siguiente `tools/list` responde con la lista completa; si una versión futura del SDK cambia esa respuesta, el test debe fallar.

### US5. El cambio queda documentado para quien actualiza
Como persona que instala una versión nueva de gomemory, quiero leer en el CHANGELOG qué cambia en el contrato MCP, para saber si afecta a mi cliente.
- C-09: Dado el CHANGELOG de la versión que publique el cambio, cuando se lee su entrada, entonces menciona el soporte verificado de MCP 2026-07-28, la retirada de la capacidad `logging` (Q1), las cinco versiones anunciadas (Q2) y `cacheScope: "private"` (Q3).

## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->
- [x] Q1. [NEEDS CLARIFICATION: ¿Retiramos la capacidad `logging` del anuncio del servidor (gomemory no emite logs MCP y Logging es obsoleto en 2026-07-28), o la mantenemos por compatibilidad con clientes 2024-11-05..2025-11-25?] → Opción 1: retirar la capacidad logging del anuncio del servidor en todas las versiones, pasando ServerOptions.Capabilities con un ServerCapabilities vacío (go-sdk v1.8.0 deja de anunciar logging y sigue infiriendo tools y resources).
- [x] Q2. [NEEDS CLARIFICATION: ¿Mantenemos las cinco versiones que anuncia el SDK (2024-11-05..2026-07-28) o restringimos con `SupportedProtocolVersions`?] → Opción 1: mantener las cinco versiones que anuncia go-sdk v1.8.0 (2024-11-05, 2025-03-26, 2025-06-18, 2025-11-25, 2026-07-28) sin SupportedProtocolVersions; los tests de contrato fijan esa lista.
- [x] Q3. [NEEDS CLARIFICATION: ¿`server/discover` y `tools/list` (sin datos del usuario: `instructions` es texto estático de `buildIntegrationBlock` y los esquemas no cambian por proyecto, salvo las tools de Octopus, que dependen de un ajuste del proyecto) quedan `public` o también pasan a `private`?] → Opción 1: cacheScope private en todos los resultados cacheables (server/discover, listas y resources/read) mediante un único ServerOptions.SetCacheable en newMCPServer; ttlMs se mantiene en 0.

## Slices
<!-- ### VS-01. comportamiento entregable
Tareas: 1, 2
Criterios: C-01 -->
### VS-01. La ruta 2026-07-28 y la ruta con `initialize` quedan fijadas por tests de contrato
Solo tests: fija el comportamiento actual (descubrimiento, tools, telemetría y versiones heredadas) antes de tocar producción.
Tareas: 1, 2, 3, 4
Criterios: C-01, C-02, C-03, C-04

### VS-02. El contrato MCP anuncia solo capacidades vigentes y marca todo resultado como privado
Cambio en `newMCPServer` (`SetCacheable` y `Capabilities`) con sus tests; depende de VS-01 para demostrar que no rompe la ruta heredada.
Tareas: 5, 6, 7
Criterios: C-05, C-06, C-07, C-08

### VS-03. El CHANGELOG documenta el cambio de contrato y la suite completa sigue en verde
Tareas: 8, 9
Criterios: C-09

## Checklist
Tests en `adapters/primary/cli/cmd_mcp_protocol_2026_test.go`: levantan `newMCPServer` sobre un transporte en memoria y hablan JSON-RPC crudo, con `_meta` 2026-07-28 por solicitud o con `initialize` heredado. Las tareas 1–4 caracterizan el comportamiento actual; su rojo se observa invirtiendo la aserción clave antes de dejarla definitiva.

- [x] 1. Añadir `TestMCP2026_DiscoverAnunciaVersionEInstrucciones` (C-01: `supportedVersions` incluye 2026-07-28 e `instructions` contiene el marcador del protocolo) → `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_DiscoverAnunciaVersionEInstrucciones$'`
- [x] 2. Añadir `TestMCP2026_ToolsListYGetContextSinInitialize` con subtests Octopus encendido y apagado (C-02: nombres == `domain.MCPToolsFor(octopus)`, `get_context` sin error) → `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_ToolsListYGetContextSinInitialize$'`
- [x] 3. Añadir `TestMCP2026_GetMemoryTelemetriaIgualQueInitialize` (C-03: misma operación `OpGetMemory` y mismos tokens raw/emitidos en `UsageRepo`; mismos bytes sumados en la huella, por ambas rutas) → `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_GetMemoryTelemetriaIgualQueInitialize$'`
- [x] 4. Añadir `TestMCPLegacy_InitializeNegociaCadaVersion` (C-04: 2024-11-05, 2025-03-26, 2025-06-18 y 2025-11-25 devuelven esa versión con `tools` y `resources` `listChanged: true`) → `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_InitializeNegociaCadaVersion$'`
- [x] 5. Configurar `ServerOptions.SetCacheable` en `newMCPServer` con `cacheScope: "private"` y `ttlMs: 0`, guiado por `TestMCP2026_CacheScopePrivado` (C-05 y C-06: `server/discover`, `tools/list`, `resources/list`, `resources/templates/list` y `resources/read` de `mem://context` y `mem://memory/{id}`) → `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_CacheScopePrivado$'`
- [x] 6. Pasar `ServerOptions.Capabilities: &mcp.ServerCapabilities{}` en `newMCPServer`, guiado por `TestMCP_CapacidadesSinLoggingYCincoVersiones` (C-07: sin `logging` en `server/discover` ni en `initialize`, `tools`/`resources` con `listChanged: true`, `supportedVersions` exacta) → `go test ./adapters/primary/cli -count=1 -run '^TestMCP_CapacidadesSinLoggingYCincoVersiones$'`
- [x] 7. Añadir `TestMCPLegacy_SetLevelSinCapacidadLogging` (C-08: con `initialize` 2024-11-05, `logging/setLevel` devuelve `{}` y la siguiente `tools/list` responde completa) → `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_SetLevelSinCapacidadLogging$'`
- [x] 8. Escribir la entrada del CHANGELOG para el cambio de contrato MCP (C-09) → `head -40 CHANGELOG.md | grep -q '2026-07-28' && head -40 CHANGELOG.md | grep -qi 'logging' && head -40 CHANGELOG.md | grep -q 'private' && head -40 CHANGELOG.md | grep -q '2024-11-05'`
- [x] 9. Ejecutar la regresión completa → `go vet ./... && go test -race -count=1 ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-02 04:56 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_DiscoverAnunciaVersionEInstrucciones$'` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/cmd_mcp_protocol_2026_test.go:187:48: cannot use usageRepo (variable of interface type ports.UsageRepository) as *persistence.UsageRepository value in struct literal: need type assertion
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-02 04:56 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_DiscoverAnunciaVersionEInstrucciones$'` (salida 1)
      --- FAIL: TestMCP2026_DiscoverAnunciaVersionEInstrucciones (0.04s)
          cmd_mcp_protocol_2026_test.go:231: supportedVersions = [2026-07-28 2025-11-25 2025-06-18 2025-03-26 2024-11-05], falta 1999-01-01
      FAIL
      FAIL	mem/adapters/primary/cli	0.588s
      FAIL
- 2026-12-02 04:56 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_DiscoverAnunciaVersionEInstrucciones$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.404s
- 2026-12-02 04:57 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_ToolsListYGetContextSinInitialize$'` (salida 1)
       review_fix_record review_promote_memory review_rejudge review_start review_status review_submit save_memory save_session_summary search_code search_memories socratica_flow start_session]
                  want domain.MCPToolsFor(false) = [end_session forget_memory get_context get_memory get_plan_context get_symbol graph_status hcd_history hcd_rename index_project judge_memories list_dependencies list_memories octopus_report octopus_route_plan octopus_route_task octopus_status pack_build pack_compress pack_retrieve pack_savings pack_show pack_stats review_consensus review_finalize review_fix_record review_promote_memory review_rejudge review_start review_status review_submit save_memory save_session_summary search_code search_memories socratica_flow start_session]
          --- FAIL: TestMCP2026_ToolsListYGetContextSinInitialize/octopus=true (0.03s)
              cmd_mcp_protocol_2026_test.go:252: tools/list = [end_session forget_memory get_context get_memory get_plan_context get_symbol graph_status hcd_history hcd_rename index_project judge_memories list_dependencies list_memories octopus_report octopus_route_plan octopus_route_task octopus_status pack_build pack_compress pack_retrieve pack_savings pack_show pack_stats review_consensus review_finalize review_fix_record review_promote_memory review_rejudge review_start review_status review_submit save_memory save_session_summary search_code search_memories socratica_flow start_session]
                  want domain.MCPToolsFor(true) = [end_session forget_memory get_context get_memory get_plan_context get_symbol graph_status hcd_history hcd_rename index_project judge_memories list_dependencies list_memories pack_build pack_compress pack_retrieve pack_savings pack_show pack_stats review_consensus review_finalize review_fix_record review_promote_memory review_rejudge review_start review_status review_submit save_memory save_session_summary search_code search_memories socratica_flow start_session]
      FAIL
      FAIL	mem/adapters/primary/cli	0.438s
      FAIL
- 2026-12-02 04:57 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_ToolsListYGetContextSinInitialize$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.462s
- 2026-12-02 04:57 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_GetMemoryTelemetriaIgualQueInitialize$'` (salida 1)
      --- FAIL: TestMCP2026_GetMemoryTelemetriaIgualQueInitialize (0.07s)
          cmd_mcp_protocol_2026_test.go:297: operación 2026 = "get_memory", quiero "other"
      FAIL
      FAIL	mem/adapters/primary/cli	0.441s
      FAIL
- 2026-12-02 04:57 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_GetMemoryTelemetriaIgualQueInitialize$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.452s
- 2026-12-02 04:57 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_InitializeNegociaCadaVersion$'` (salida 1)
      --- FAIL: TestMCPLegacy_InitializeNegociaCadaVersion (0.11s)
          --- FAIL: TestMCPLegacy_InitializeNegociaCadaVersion/2024-11-05 (0.03s)
              cmd_mcp_protocol_2026_test.go:324: capabilities.tools = map[listChanged:true], quiero listChanged true
          --- FAIL: TestMCPLegacy_InitializeNegociaCadaVersion/2025-03-26 (0.02s)
              cmd_mcp_protocol_2026_test.go:324: capabilities.tools = map[listChanged:true], quiero listChanged true
          --- FAIL: TestMCPLegacy_InitializeNegociaCadaVersion/2025-06-18 (0.03s)
              cmd_mcp_protocol_2026_test.go:324: capabilities.tools = map[listChanged:true], quiero listChanged true
          --- FAIL: TestMCPLegacy_InitializeNegociaCadaVersion/2025-11-25 (0.03s)
              cmd_mcp_protocol_2026_test.go:324: capabilities.tools = map[listChanged:true], quiero listChanged true
      FAIL
      FAIL	mem/adapters/primary/cli	0.496s
      FAIL
- 2026-12-02 04:57 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_InitializeNegociaCadaVersion$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.495s
- 2026-12-02 04:58 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_CacheScopePrivado$'` (salida 1)
      --- FAIL: TestMCP2026_CacheScopePrivado (0.04s)
          --- FAIL: TestMCP2026_CacheScopePrivado/server/discover (0.00s)
              cmd_mcp_protocol_2026_test.go:357: cacheScope = "public", quiero "private"
          --- FAIL: TestMCP2026_CacheScopePrivado/tools/list (0.00s)
              cmd_mcp_protocol_2026_test.go:357: cacheScope = "public", quiero "private"
          --- FAIL: TestMCP2026_CacheScopePrivado/resources/list (0.00s)
              cmd_mcp_protocol_2026_test.go:357: cacheScope = "public", quiero "private"
          --- FAIL: TestMCP2026_CacheScopePrivado/resources/templates/list (0.00s)
              cmd_mcp_protocol_2026_test.go:357: cacheScope = "public", quiero "private"
          --- FAIL: TestMCP2026_CacheScopePrivado/resources/read_mem://context (0.00s)
              cmd_mcp_protocol_2026_test.go:357: cacheScope = "public", quiero "private"
          --- FAIL: TestMCP2026_CacheScopePrivado/resources/read_mem://memory/1 (0.00s)
              cmd_mcp_protocol_2026_test.go:357: cacheScope = "public", quiero "private"
      FAIL
      FAIL	mem/adapters/primary/cli	0.412s
      FAIL
- 2026-12-02 04:58 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_CacheScopePrivado$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.401s
- 2026-12-02 04:58 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP_CapacidadesSinLoggingYCincoVersiones$'` (salida 1)
      --- FAIL: TestMCP_CapacidadesSinLoggingYCincoVersiones (0.06s)
          --- FAIL: TestMCP_CapacidadesSinLoggingYCincoVersiones/server/discover (0.03s)
              cmd_mcp_protocol_2026_test.go:390: capabilities anuncia logging: map[logging:map[] resources:map[listChanged:true] tools:map[listChanged:true]]
          --- FAIL: TestMCP_CapacidadesSinLoggingYCincoVersiones/initialize (0.03s)
              cmd_mcp_protocol_2026_test.go:405: capabilities anuncia logging: map[logging:map[] resources:map[listChanged:true] tools:map[listChanged:true]]
      FAIL
      FAIL	mem/adapters/primary/cli	0.544s
      FAIL
- 2026-12-02 04:58 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCP_CapacidadesSinLoggingYCincoVersiones$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.425s
- 2026-12-02 04:58 -05:00 · tarea 7 · rojo observado · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_SetLevelSinCapacidadLogging$'` (salida 1)
      --- FAIL: TestMCPLegacy_SetLevelSinCapacidadLogging (0.03s)
          cmd_mcp_protocol_2026_test.go:418: logging/setLevel respondió éxito map[]; esperaba error
      FAIL
      FAIL	mem/adapters/primary/cli	0.517s
      FAIL
- 2026-12-02 04:59 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_SetLevelSinCapacidadLogging$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.451s
- 2026-12-02 04:59 -05:00 · tarea 8 · rojo observado · caducada · `head -40 CHANGELOG.md | grep -q '2026-07-28' && head -40 CHANGELOG.md | grep -qi 'logging' && head -40 CHANGELOG.md | grep -q 'private' && head -40 CHANGELOG.md | grep -q '2024-11-05'` (salida 1)
- 2026-12-02 04:59 -05:00 · tarea 8 · verde · caducada · `head -40 CHANGELOG.md | grep -q '2026-07-28' && head -40 CHANGELOG.md | grep -qi 'logging' && head -40 CHANGELOG.md | grep -q 'private' && head -40 CHANGELOG.md | grep -q '2024-11-05'` (salida 0)
- 2026-12-02 04:59 -05:00 · tarea 9 · verde · vigente · `go vet ./... && go test -race -count=1 ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.357s
      ok  	mem/adapters/secondary/hostbind	1.416s
      ok  	mem/adapters/secondary/i18n	1.244s
      ok  	mem/adapters/secondary/launcher	1.702s
      ok  	mem/adapters/secondary/persistence	309.467s
      ok  	mem/adapters/secondary/release	1.828s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.478s
      ok  	mem/adapters/secondary/speckit	1.238s
      ok  	mem/adapters/secondary/tokens	1.192s
      ok  	mem/adapters/secondary/usage	1.217s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	267.275s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	2.228s
      ok  	mem/domain/i18n	1.189s
      ok  	mem/infrastructure	10.565s
      ok  	mem/tests/contract	233.643s
      ok  	mem/tests/integration	376.236s
      ?   	mem/version	[no test files]
- 2026-12-02 05:06 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_DiscoverAnunciaVersionEInstrucciones$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.404s
- 2026-12-02 05:06 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_ToolsListYGetContextSinInitialize$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.438s
- 2026-12-02 05:06 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_GetMemoryTelemetriaIgualQueInitialize$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.417s
- 2026-12-02 05:06 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_InitializeNegociaCadaVersion$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.440s
- 2026-12-02 05:06 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCP2026_CacheScopePrivado$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.384s
- 2026-12-02 05:06 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCP_CapacidadesSinLoggingYCincoVersiones$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.420s
- 2026-12-02 05:06 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/cli -count=1 -run '^TestMCPLegacy_SetLevelSinCapacidadLogging$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.400s
- 2026-12-02 05:06 -05:00 · tarea 8 · verde · vigente · `head -40 CHANGELOG.md | grep -q '2026-07-28' && head -40 CHANGELOG.md | grep -qi 'logging' && head -40 CHANGELOG.md | grep -q 'private' && head -40 CHANGELOG.md | grep -q '2024-11-05'` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión aacfcf58549e.
