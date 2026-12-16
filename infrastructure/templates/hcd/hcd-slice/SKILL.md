---
name: hcd-slice
description: "Paso slice de HCD (solo ceremonia completa): divide la definición aprobada en incrementos entregables."
---

# HCD — slices

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. En la sección **Slices** de `doc_path`, escribe un bloque por incremento:

   ```markdown
   ### VS-01. Comportamiento observable que se entrega
   Tareas: 1, 2
   Criterios: C-01
   ```

2. Cada slice entrega un comportamiento comprobable y atraviesa solo las capas necesarias. Prepara el siguiente slice sin exigir el diseño completo de toda la unidad.
3. Entre todos los slices deben cubrir **todos** los criterios de las historias. `mem hcd analyze --json` reporta un criterio sin cubrir, una tarea fuera de todo slice o una referencia inexistente.
4. Las tareas que citas las escribes en `/hcd-tasks`.
