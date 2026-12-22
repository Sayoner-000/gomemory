---
name: hcd-close
description: "Paso close de HCD: cierra o cancela la unidad con la aprobación citada de la persona."
---

# HCD — cerrar

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. Solo con `stage: close`. Reutiliza el análisis vigente de `/hcd-analyze` si coincide la unidad, `work_revision`, huella de código y normas, sin intervención posterior. Si falta, cambió algo o hay dudas, ejecuta `/hcd-analyze` antes de pedir aprobación. Un campo `findings` vacío en otra operación no acredita un análisis. No repitas el informe; el motor vuelve a comprobar los hallazgos al cerrar y rechaza cualquier `CRITICAL`.
   - **Fusión vigente.** El motor comprueba `## Fusión` en `analyze` y `close` y bloquea con `CRITICAL` si falta, cita otra `work_revision` o declara omisión (`omitida:`) en ceremonia completa (o sin motivo en Vía rápida). Si el motor devuelve `next_action: hcd-fusion`, vuelve a `/hcd-fusion` antes de pedir la aprobación.
2. Presenta a la persona qué se cierra:
   - unidad, `doc_path` y `work_revision` (12 hexadecimales);
   - cada tarea con su evidencia, incluido el rojo y el verde de un `fix`;
   - las evidencias manuales y los `warnings`, como límites de lo que se demostró.
3. Pregunta: «¿Apruebas el cierre de <id> sobre la revisión <work_revision>?».
4. Con su respuesta literal: `mem hcd close --quote "<respuesta>" --json --client <agente>`. Si responde `invalid_quote`, vuelve a preguntar.
5. **Cancelar**: solo si la persona lo pide, `mem hcd cancel --quote "<su motivo>" --json --client <agente>`.

6. **Integración y publicación fuera de HCD.** Por defecto (`hcd_git_flow=off`), HCD no hace commit, push ni PR: el expediente en `hcd/` permanece en el árbol de trabajo y se integra (solo o en lote con otras unidades) mediante la skill `gitlab-release`, preparando únicamente los archivos del cambio. Solo si el proyecto activó explícitamente `per-unit` y el cierre incluye comandos en `warnings`, propónlos tal cual con sus comillas simples y ejecútalos únicamente con la confirmación de la persona. El motor nunca escribe en Git.

El documento en `hcd/` viaja en el commit o el PR del cambio.
