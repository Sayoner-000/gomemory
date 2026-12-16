---
name: hcd-clarify
description: "Paso clarify de HCD: resuelve con la persona las aclaraciones abiertas, una pregunta a la vez."
---

# HCD — aclarar

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. Lista las aclaraciones abiertas del documento: líneas `- [ ] Qn.` y marcadores `[NEEDS CLARIFICATION: …]`.
2. Para un marcador sin pregunta registrada, regístrala: `mem hcd clarify --ask "pregunta" --json --client <agente>`. Responde con el `clarification` que devuelve (`Q1`, `Q2`…).
3. Haz **una pregunta a la vez**, con 2 a 4 opciones y tu recomendación justificada. Espera la respuesta de la persona.
4. Registra su respuesta: `mem hcd clarify --id Qn --answer "<respuesta de la persona>" --json --client <agente>`. El motor la escribe en el documento y la guarda como decisión. Si la persona contesta solo con el número o la letra de una opción («2»), regístrala como `N — texto de la opción` («2 — cerrar igualmente»): el motor rechaza una respuesta que solo nombra la opción, porque en el historial no se entendería.
5. Si la respuesta resolvía un marcador, sustituye el marcador en su sección por el contenido acordado.
6. Repite hasta que el paso deje de ser `clarify`.
