---
name: hcd-verify
description: "Paso verify de HCD: registra la evidencia de cada tarea ejecutando su comprobación con el motor."
---

# HCD — verificar

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. Durante implementación, comprueba la tarea actual; no recorras todas las tareas caducadas después de cada edición. Si necesitas identificar qué pruebas cubren el diff actual sin lanzar toda la suite, consulta `mem hcd impact --json --client <agente>` (`affected_tests` y `suggested_commands`, respetando si `coverage` es `partial` o `unavailable`). No ejecutes la misma comprobación fuera y dentro del motor: `verify` ejecuta y registra en una sola operación; elige CLI o MCP, no ambos. Mientras queden tareas pendientes, las caducadas (`stale`) cuentan como progreso: el motor sigue en `implement` y no las lista como no verificadas. No revalides tareas anteriores solo por caducidad; atiende inmediatamente cualquier fallo real. Hacer commit sin cambiar contenido no caduca nada. Antes del cierre, sin tareas pendientes y con el código estable, el motor dirige `next_action` primero a `/hcd-fusion` (obligatoria en ceremonia completa; en Vía rápida admite `omitida: <motivo>` sin señales) y, con la sección `## Fusión` vigente y sus tareas resueltas, revalida **todas las caducadas en una sola llamada** con `mem hcd verify --stale --json --client <agente>`, y comprueba que el motor permita cerrar.
2. Ejecuta su comprobación a través del motor:
   - **Verde**: `mem hcd verify --task N --json --client <agente> -- '<comando>'`
   - **Revalidar caducadas (1 llamada)**: `mem hcd verify --stale --json --client <agente>` sin comando reejecuta, para cada tarea caducada, el último comando que pasó; las que comparten comando se agrupan en una sola evidencia. Una tarea que solo pasó con evidencia manual se vuelve a observar con `--task N --manual`. Si una regresión cubre de verdad todas las caducadas, puedes pasarla tras `--`: `mem hcd verify --stale --json --client <agente> -- '<suite de regresión>'`.
   - **Rojo** (antes del cambio): añade `--expect-fail`.
   - **Manual** (no automatizable): `mem hcd verify --task N --manual '<qué observaste>' --json`. Queda marcada como manual.
   - Una evidencia puede cubrir varias tareas: `--task 2,3`, solo si el comando comprueba todas ellas. Agrupa comprobaciones finales sobre código estable; no atribuyas cobertura a tareas que el comando no prueba.
3. `--json` y `--client` van **antes** de `--`: todo lo que sigue es el comando.
4. Lee `data.evidence`: `passed`, `red_observed`, `exit_code` y `excerpt`. Si falló, corrige y vuelve a verificar. No reinterpretes un fallo como éxito.
5. Lee el estado devuelto por `verify`: no repitas `show` inmediatamente si no hubo cambios, interrupciones ni otro agente trabajando. Una llamada basta para ejecutar y registrar; Codemode no requiere repetirla por CLI. Mantén una verificación por llamada para permitir intervención entre comprobaciones.
6. Cuando el paso sea `close`, sigue con `/hcd-close`, que comprueba la vigencia de `/hcd-analyze`. Nunca omitas los gates ni la aprobación humana.
