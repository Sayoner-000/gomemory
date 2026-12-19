# Descomponer cmd_hook.go con hookContext sin globales ni os.Exit internos

ID: HCD-114
Tipo: technical
Carril: fast
Motivo: Refactor técnico acotado de modularidad sin cambiar el contrato de los 23 hooks

## Intención
Partir adapters/primary/cli/cmd_hook.go (1.985 LOC) en módulos por familia de evento (sesión, prompt, compactación, plan, stdin) sobre un hookContext por invocación, eliminando las variables globales de paquete (hookDeps, hookStdin, hookStdinRead) y los os.Exit dentro de los handlers.


## Alcance
Incluido: introducir `hookContext` por invocación en `adapters/primary/cli`, eliminar las variables globales de paquete (`hookDeps`, `hookStdin`, `hookStdinRead`) y los `os.Exit` dentro de los handlers, y descomponer `adapters/primary/cli/cmd_hook.go` (1.985 LOC) en 6 archivos cohesivos (<650 LOC cada uno) sin alterar la salida ni los códigos de salida de los 23 eventos de hook.
- `adapters/primary/cli/cmd_hook.go`: struct `hookContext`, despachador `CmdHook` (único punto de `os.Exit` cuando el código de salida es distinto de 0), guarda de reentrada `dropDuplicateHook`, `writeHookOutput` y `firstOr`.
- `adapters/primary/cli/hook_stdin.go`: lectura acotada de stdin por instancia en `hookContext` (`readStdin`, `readStdinRaw`, `readBounded`), adopción de conversación (`adoptHookConversation`), checkpoints de actividad y reindexado incremental.
- `adapters/primary/cli/hook_session.go`: ciclo de sesión (`hookSessionStart`, `hookSessionEnd`, `endOwnSession`, `backupSessionSnapshot`, `ensureActiveSession`), turnos (`hookTurnEnd`), subagentes (`hookSubagentStart`, `hookSubagentStop`) y actividad de canales (`hookChannelActivity`).
- `adapters/primary/cli/hook_compaction.go`: compactación (`hookPreCompact`, `hookPostCompact`, `hookCompactionContext`, `hookCompactSummary`, `printRecoveryAndContext`).
- `adapters/primary/cli/hook_prompt.go`: `hookUserPromptSubmit`, `hookNudge`, `hookPrompt`, `hookSocraticaDecide`, `hookAgentNotice`, `hookOctopusDelegationPolicy` y helpers de bootstrap/recordatorios.
- `adapters/primary/cli/hook_plan.go`: `hookPlanApproved`, `hookPlanGuard`, `hookPlanEntered` y helpers de marcadores/documento de plan.
- Normas aplicables: Constitución (`521cfe46f409`) §4 (sin estado global mutable), §6 (funciones y archivos cohesivos), §10 (pruebas deterministas); Playbook (`fd576035ef3f`) `HCD-CLEAN-01`, `HCD-CLEAN-03`, `HCD-SOLID-SRP` y `HCD-EVIDENCE-01`.

Excluido: cambios en la semántica o protocolo JSON de salida de los 23 hooks, cambios en `adapters/primary/cli/hook_agy.go`, `adapters/primary/cli/hook_expand.go`, `adapters/primary/cli/hook_guard.go` o `adapters/primary/cli/hook_tool_output.go`, y segmentación de `clikit.Deps` (cubierta por HCD-115).

## ¿Qué pasa si no lo hacemos?
`adapters/primary/cli/cmd_hook.go` concentra casi 2.000 líneas mezclando 23 eventos distintos, comparte estado global mutable (`hookDeps`, `hookStdin`, `hookStdinRead`) que impide probar o reutilizar handlers en paralelo de forma segura, y llama a `os.Exit` en 21 puntos internos que abortan el proceso y dificultan las pruebas unitarias directas.

## Alternativa más barata
Dividir el archivo por copiar-pegar dejando las 3 variables globales y los `os.Exit` internos. Reduciría el tamaño por archivo pero mantendría el acoplamiento por estado global y la imposibilidad de probar los handlers en proceso; introducir `hookContext` en la misma pasada tiene coste marginal mínimo y resuelve ambas causas raíz.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Introducir `hookContext` en `adapters/primary/cli/cmd_hook.go`, eliminar los globales (`hookDeps`, `hookStdin`, `hookStdinRead`) y los `os.Exit` internos de los handlers, y añadir prueba unitaria en proceso de aislamiento de `hookContext` → `go test ./adapters/primary/cli -run 'TestHookContext|TestSesionPropia|TestHook'`
- [x] 2. Extraer stdin, conversación y checkpoints a `adapters/primary/cli/hook_stdin.go` y compactación a `adapters/primary/cli/hook_compaction.go` → `go test ./adapters/primary/cli -run 'TestHCD001|TestHCD002|TestCompact'`
- [x] 3. Extraer ciclo de sesión, turnos, subagentes y canales a `adapters/primary/cli/hook_session.go` → `go test ./adapters/primary/cli -run 'TestSession|TestSesion|TestHCD037|TestSubagent'`
- [x] 4. Extraer prompts, socrática, octopus y bootstrap a `adapters/primary/cli/hook_prompt.go` y plan a `adapters/primary/cli/hook_plan.go`, dejando todos los archivos <650 LOC → `go test ./adapters/primary/cli -run 'TestHCD077|TestHCD101|TestPlan|TestPrompt|TestOctopus'`
- [x] 5. Verificar regresión completa en `adapters/primary/cli`, `tests/contract` y `go vet ./...` → `go vet ./... && go test ./adapters/primary/cli`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-19 16:31 -05:00 · tarea 1 · falló · caducada · `go test ./adapters/primary/cli -run 'TestHookContext|TestSesionPropia|TestHook'` (salida 1)
      # mem/adapters/primary/cli [mem/adapters/primary/cli.test]
      adapters/primary/cli/hook_guard.go:225:32: undefined: readHookStdinRaw
      FAIL	mem/adapters/primary/cli [build failed]
      FAIL
- 2026-12-19 16:31 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHookContext|TestSesionPropia|TestHook'` (salida 0)
      ok  	mem/adapters/primary/cli	0.669s
- 2026-12-19 16:32 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD001|TestHCD002|TestCompact'` (salida 0)
      ok  	mem/adapters/primary/cli	0.685s
- 2026-12-19 16:32 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run 'TestSession|TestSesion|TestHCD037|TestSubagent'` (salida 0)
      ok  	mem/adapters/primary/cli	0.513s
- 2026-12-19 16:32 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -run 'TestHCD077|TestHCD101|TestPlan|TestPrompt|TestOctopus'` (salida 0)
      ok  	mem/adapters/primary/cli	0.836s
- 2026-12-19 16:32 -05:00 · tarea 5 · verde · vigente · `go vet ./... && go test ./adapters/primary/cli` (salida 0)
      ok  	mem/adapters/primary/cli	32.538s

## Siguiente
Cerrada con aprobación sobre la revisión f20edbe8117e.
