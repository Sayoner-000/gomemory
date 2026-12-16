---
name: hcd-implement
description: "Paso implement de HCD: implementa las tareas con TDD, observando el rojo antes del cambio."
---

# HCD — implementar

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. Aplica las reglas de la Constitución y el Playbook acordadas al definir (Arquitectura Limpia, SOLID: capas, estilo y pruebas).
   - Al retomar, aplica el preflight Git de la skill `hcd` antes de editar, sin repetir decisiones vigentes. `data.git` es informativo. Deja la integración de ramas, lotes y PR/MR a `gitlab-release`. No ejecutes operaciones de escritura en Git sin petición explícita de la persona.
   - Antes de editar símbolos o archivos compartidos, mide su radio de impacto con `mem hcd impact --symbol <S> --json --client <agente>` (o `--files <ruta>`) para conocer llamadores y pruebas afectadas sin adivinar.
2. **Rojo antes del cambio en toda tarea con un test automatizable** (en un `fix`, siempre en la tarea 1). Escribe o ajusta primero el test y ejecútalo antes de tocar el código:
   `mem hcd verify --task N --expect-fail --json --client <agente> -- '<comprobación>'`. Debe salir `red_observed: true`; si no, la comprobación no demuestra el fallo y hay que corregirla. Una tarea no automatizable (observación manual, regresión final) declara en su línea por qué no tiene rojo.
   - Itera con la comprobación acotada de la tarea a través de `mem hcd verify`, no con la suite completa. No ejecutes la misma comprobación fuera y dentro del motor: `verify` ejecuta y registra en una sola operación; elige CLI o MCP, no ambos. Mientras queden tareas pendientes, las caducadas cuentan como progreso. No revalides tareas anteriores solo por caducidad; conserva su evidencia histórica y atiende inmediatamente cualquier fallo real. Antes del cierre, sin tareas pendientes y con el código estable, revalida todas las caducadas en una sola llamada con `mem hcd verify --stale --json --client <agente>` (reejecuta el comando propio de cada una) y comprueba que el motor permita cerrar.
3. Implementa **una tarea a la vez**, dentro del alcance aprobado. Una ampliación de alcance pasa por `/hcd-clarify`.
4. Verifica el verde de la tarea actual con `/hcd-verify` antes de pasar a la siguiente. La caducidad de tareas anteriores no exige revalidarlas en este paso. No confundas evidencia histórica con verificación vigente.
