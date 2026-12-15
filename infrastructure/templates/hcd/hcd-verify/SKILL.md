---
name: hcd-verify
description: "Paso verify de HCD: registra la evidencia de cada tarea ejecutando su comprobación con el motor."
---

# HCD — verificar

## Reglas comunes

1. **Motor primero.** Al empezar, ejecuta `mem hcd show --json --client <agente>` (o `./mem` si `mem` no está en el PATH). El paso (`stage`) y la siguiente skill (`next_action`) salen del motor, nunca de la memoria de la conversación.
2. **Sin motor no hay avance.** Si el motor no existe o responde `internal`, informa la limitación y detente. No edites `hcd/` para simular un estado.
3. **Las mutaciones van por el motor.** Redactas el documento de la unidad (`doc_path`), pero las aclaraciones, aprobaciones, evidencias y cierres solo se registran con `mem hcd clarify`, `approve`, `verify`, `close` o `cancel`. No marques casillas ni escribas en la sección Evidencia a mano.
4. **Preguntar antes que suponer.** Ante una ambigüedad que cambie comportamiento, contrato, datos, seguridad o alcance, abre una aclaración con `mem hcd clarify --ask` y pregunta con 2 a 4 opciones y una recomendación justificada. No elijas la interpretación más probable.
5. **Aprobación citada.** Para aprobar o cerrar, muestra la revisión de 12 hexadecimales, pide una elección explícita y pasa la respuesta literal de la persona en `--quote`. Nunca redactes tú la cita.
6. **La casilla no es la prueba.** Una tarea solo está hecha cuando `mem hcd verify` registró su comprobación vigente. Si cambias código después, la evidencia caduca y hay que volver a verificar.
7. **Siguiente paso único.** Termina cada respuesta con el `next_action` del motor: la skill siguiente y por qué. Los `warnings` son informativos y no sustituyen ni compiten con `next_action`.
8. **Privacidad.** No pongas secretos en el documento, las evidencias ni las citas.
9. **Normas sin relecturas.** Lee `mem constitution` y `mem playbook` **una sola vez al definir** la unidad y cita las secciones aplicables. En los pasos restantes cita únicamente sus huellas (`constitution_revision` y `playbook_revision`), salvo que `norms_changed` sea `true` (en ese caso, relee lo que cambió y vuelve a aprobar con `/hcd-approve`).

1. Durante implementación, comprueba la tarea actual; no recorras todas las tareas caducadas después de cada edición. Si necesitas identificar qué pruebas cubren el diff actual sin lanzar toda la suite, consulta `mem hcd impact --json --client <agente>` (`affected_tests` y `suggested_commands`, respetando si `coverage` es `partial` o `unavailable`). No ejecutes la misma comprobación fuera y dentro del motor: `verify` ejecuta y registra en una sola operación; elige CLI o MCP, no ambos. Mientras queden tareas pendientes, las caducadas (`stale`) cuentan como progreso: el motor sigue en `implement` y no las lista como no verificadas. No revalides tareas anteriores solo por caducidad; atiende inmediatamente cualquier fallo real. Hacer commit sin cambiar contenido no caduca nada. Antes del cierre, sin tareas pendientes y con el código estable, revalida **todas las caducadas en una sola llamada** con `mem hcd verify --stale --json --client <agente>`, y comprueba que el motor permita cerrar.
2. Ejecuta su comprobación a través del motor:
   - **Verde**: `mem hcd verify --task N --json --client <agente> -- '<comando>'`
   - **Revalidar caducadas (1 llamada)**: `mem hcd verify --stale --json --client <agente>` sin comando reejecuta, para cada tarea caducada, el último comando que pasó; las que comparten comando se agrupan en una sola evidencia. Una tarea que solo pasó con evidencia manual se vuelve a observar con `--task N --manual`. Si una regresión cubre de verdad todas las caducadas, puedes pasarla tras `--`: `mem hcd verify --stale --json --client <agente> -- '<suite de regresión>'`.
   - **Rojo** (antes del cambio): añade `--expect-fail`.
   - **Manual** (no automatizable): `mem hcd verify --task N --manual '<qué observaste>' --json`. Queda marcada como manual.
   - Una evidencia puede cubrir varias tareas: `--task 2,3`, solo si el comando comprueba todas ellas. Agrupa comprobaciones finales sobre código estable; no atribuyas cobertura a tareas que el comando no prueba.
3. `--json` y `--client` van **antes** de `--`: todo lo que sigue es el comando.
4. Lee `data.evidence`: `passed`, `red_observed`, `exit_code` y `excerpt`. Si falló, corrige y vuelve a verificar. No reinterpretes un fallo como éxito.
5. Lee el estado devuelto por `verify`: no repitas `show` inmediatamente si no hubo cambios, interrupciones ni otro agente trabajando. Una llamada basta para ejecutar y registrar; Codemode no requiere repetirla por CLI. Mantén una verificación por llamada para permitir intervención entre comprobaciones.
6. Cuando el paso sea `close`, sigue con `/hcd-analyze` y `/hcd-close`. Nunca omitas los gates ni la aprobación humana.
