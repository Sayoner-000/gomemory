---
name: hcd-analyze
description: Analiza la coherencia de una unidad HCD (trazabilidad, aprobación, aclaraciones y evidencia) sin escribir nada.
---

# HCD — analizar

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

1. Ejecuta `mem hcd analyze --json --client <agente>`. Es una consulta: no cambia estado, documento ni evidencia.
2. Presenta los `findings` agrupados por severidad:
   - **CRITICAL** bloquea el cierre: faltantes, aclaraciones abiertas, aprobación ausente o caducada, y evidencia pendiente cuando ya toca verificar o cerrar.
   - **HIGH**: trazabilidad rota (historia sin criterio, criterio que ningún slice cubre, tarea fuera de todo slice, referencia inexistente).
   - **MEDIUM**: evidencia manual, proyecto sin git, tareas aún sin evidencia durante la implementación, o ciclos de importación (`IMPORT-CYCLES`, informativo y no bloqueante).
3. Revisa `data.impact` si está presente: resume archivos modificados, `affected_tests`, `suggested_commands`, `cycles` y declara explícitamente si la cobertura (`coverage`) fue `partial` o `unavailable`.
4. Para cada hallazgo, propón la corrección concreta y la skill que la hace (`/hcd-define`, `/hcd-slice`, `/hcd-tasks`, `/hcd-verify`…). No lo corrijas sin decírselo a la persona.
5. Úsala antes de implementar y antes de cerrar. Identifica el resultado por unidad, `work_revision`, `fingerprint` y huellas de normas para poder reutilizarlo sin repetir la consulta.
