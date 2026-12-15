---
name: hcd-define
description: "Paso define de HCD: redacta el documento de la unidad hasta que el motor no liste faltantes."
---

# HCD — definir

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

1. Abre `doc_path` y completa solo los `pending_checks` restantes (si la unidad viene de un plan aprobado con `--from-plan`, conserva la intención, el alcance y el checklist importados sin volver a descomponer):
   - **Intención** y **Alcance** (`Incluido:` y `Excluido:`).
   - **¿Qué pasa si no lo hacemos?** y **Alternativa más barata**: si la respuesta honesta es «nada» o hay una alternativa más barata, dilo a la persona antes de seguir.
   - **Reproducción** (solo `fix`): el comando o los pasos que hoy fallan.
   - **Historias** (solo carril `full`): `### US1. título`, una línea «Como…, quiero…, para…» y criterios `- C-01: Dado…, cuando…, entonces…`. Cada historia necesita al menos un criterio observable.
2. Lo que no sepas no lo inventes: escribe `[NEEDS CLARIFICATION: pregunta]` en su lugar y el motor te llevará a `/hcd-clarify`.
3. Si el título ya no describe la unidad, cámbialo con `mem hcd rename --title "…" --json --client <agente>` (tool MCP `hcd_rename`): renombra título y archivo sin perder evidencia ni aprobaciones. No muevas el archivo a mano.
4. Vuelve a ejecutar `mem hcd show --json` hasta que el paso deje de ser `define`. El motor solo comprueba que el contenido esté presente; que sea correcto lo decides con la persona.
5. **Examen socrático de la definición (solo carril `full`)**:
   Antes de avanzar hacia la aprobación, la persona recibe el examen de supuestos, evidencia, alternativas y criterios.
   - Formula entre cero y tres preguntas útiles a la persona (límite estricto de tres preguntas).
   - Justificación de cero preguntas: formular cero preguntas es el camino preferido si el contexto basta o si la unidad viene de un plan aprobado sin dudas abiertas; indícalo brevemente en el resumen.
   - En modo plan (plan mode): mantén el examen en la conversación y difiere cualquier mutación hasta que el anfitrión permita comandos.
   - Reanudación: si `data.definition_review.socratic` ya es `complete` para la revisión actual, retómalo sin repetir preguntas.
   - Registro: registra el resultado mediante:
     `mem hcd review --kind socratic --action complete --revision <rev> --operation-id <id> --input <archivo|-> --json --client <agente>`
   - Las omisiones no pueden incluir respuestas supuestas. Los bloqueos (`blocking: true`) exigen referencia a una aclaración (`clarification_id`) y se resuelven con `mem hcd clarify`; registrar la omisión no los cierra.
