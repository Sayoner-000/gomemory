---
name: hcd-define
description: "Paso define de HCD: redacta el documento de la unidad hasta que el motor no liste faltantes."
---

# HCD — definir

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. Abre `doc_path` y completa solo los `pending_checks` restantes (si la unidad viene de un plan aprobado con `--from-plan`, conserva la intención, el alcance y el checklist importados sin volver a descomponer):
   - **Intención** y **Alcance** (`Incluido:` y `Excluido:`).
   - **Hogar canónico** (opcional, solo `feature` y `evolution`): propón en el Alcance una línea `Hogar canónico: <capa, paquete o archivo>` que diga dónde vive la lógica nueva y qué utilidades existentes reutiliza (§16.1). El motor no la exige; `/hcd-fusion` la contrasta con el diff.
   - **Dependencias** (solo si el alcance añade o actualiza librerías en un manifiesto o lockfile): valida cada una sin clave, con Context7 anónimo y con el comando público de su registro, y cita en «Antecedentes e impacto» la versión estable elegida y las fuentes (HCD-DEPS-01).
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
