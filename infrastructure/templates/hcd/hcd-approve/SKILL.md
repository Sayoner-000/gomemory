---
name: hcd-approve
description: "Paso approve de HCD (solo ceremonia completa): la persona aprueba la revisión exacta de la definición."
---

# HCD — aprobar la definición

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

1. Solo en el carril `full`, con `stage: approve` o con `norms_changed: true`, y nunca con faltantes ni aclaraciones abiertas. En la Vía rápida no hay este paso: se aprueba al cerrar.
2. **Revisión splash antes de aprobar (tope: 1 ronda completa).** Comprueba primero `data.definition_review` en la salida del motor (`splash`, `splash_recheck_only`, `splash_open_findings`). Si ya está completada o decidida para la revisión actual, retómala sin repetir la oferta.
   - **Primera ronda** (`splash_recheck_only: false`): Ofrece una única revisión completa: «¿Lanzo splash para revisar la definición?».
   - **Rondas posteriores tras corregir hallazgos** (`splash_recheck_only: true`): el motor bloquea abrir otra ronda completa. Solo ofrece re-comprobar los hallazgos abiertos listados en `splash_open_findings` con `--recheck` (o registrar `--action skip` para aprobar directamente). En `--recheck` no se admiten hallazgos nuevos fuera de los abiertos previos.
   - Si la persona omite splash, registra su cita literal:
     `mem hcd review --kind splash --action skip --revision <definition_revision> --operation-id <id> --quote "<respuesta>" --client <agente>`
     Una vez registrada la omisión, la aprobación sigue sin la revisión en el paso 3.
   - Si la persona acepta, registra su cita literal:
     `mem hcd review --kind splash --action accept --revision <definition_revision> --operation-id <id> --quote "<respuesta>" --client <agente>`
   - Cómo se lanza: registra el intento con `mem hcd review --kind splash --action start --revision <definition_revision> --operation-id <id> --attempt <attempt_id> [--recheck] --client <agente>`. Lanza el subagente: en Claude Code y OpenCode, el subagente `splash`; en agy, `invoke_subagent` con `TypeName: "splash"`; en Codex, `spawn_agent(agent_type: "splash", fork_turns: "none")`. Aviso de aislamiento por instrucciones en Codex: el aislamiento de MCP es por instrucciones del prompt, no una capacidad impuesta demostrada. Pásale la ruta del documento y esta lente cerrada: rutas y nombres citados que no existen, criterios que no se pueden comprobar y contradicciones entre secciones o con las aclaraciones (en `--recheck`, pásale únicamente los hallazgos abiertos de `splash_open_findings` para verificar si quedaron resueltos, sin ampliar alcance).
   - Con el informe completado: registra el resultado con `mem hcd review --kind splash --action complete --revision <definition_revision> --operation-id <id> [--recheck] --input <informe.json>`. Muestra los hallazgos antes de la definición, tal como llegan (severidad, cita, problema y pregunta). Un Blocker impide pedir la cita: propón la corrección o no sigas hasta que se corrija o la persona lo descarta de forma explícita mediante `mem hcd review --kind splash --action dismiss --revision <definition_revision> --operation-id <id> --finding <id> --quote "<cita de descarte>"`. Major y Nit son informativos: propón corregirlos y deja que la persona decida.
   - Si `splash` falla o no está disponible: registra `mem hcd review --kind splash --action fail` o `--action unavailable`. Si no está disponible (no existe ese subagente o el agente no puede lanzar subagentes), dilo en una línea: «splash no está disponible aquí; lo instala `mem setup`». Tras un fallo o indisponibilidad, pide a la persona una nueva decisión explícita para registrar `--action skip`; la aprobación sigue sin la revisión solo con esa omisión registrada.
3. Presenta a la persona **todo lo que se aprueba**, sección por sección: intención, reproducción (en un `fix`), alcance (incluido y excluido), «¿qué pasa si no lo hacemos?», «alternativa más barata», historias con sus criterios y aclaraciones resueltas, junto con `definition_revision` y las huellas de Constitución y Playbook vigentes (`constitution_revision`, `playbook_revision`). Si `norms_changed` es `true`, explica qué cambió en las normas y cómo afecta a la definición.
4. Pregunta: «¿Apruebas la definición <id> en la revisión <definition_revision>?».
5. Con su respuesta literal: `mem hcd approve --quote "<respuesta>" --json --client <agente>`. Se aceptan «apruebo», «aprobar» o la revisión; si el motor responde `invalid_quote`, vuelve a preguntar.
6. Si después cambia cualquier sección de la definición (intención, reproducción, alcance, «¿qué pasa si no lo hacemos?», «alternativa más barata», historias o aclaraciones), la aprobación deja de valer y el motor vuelve a este paso. Añadir slices o tareas no la invalida.
