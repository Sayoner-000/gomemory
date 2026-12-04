# HCD-077 · Medición del «antes»

Fecha: 2026-12-04 · `gomemory 2.63.0` (binario instalado, `~/.local/bin/mem`) · comando del hook: `mem hook user-prompt-submit --emit=json`, el mismo que instala hoy `setup-mcp` para Codex.

Script: `docs/evidence/hcd077/measure.sh <mem> --emit=json`. Usa un proyecto y un `HOME` temporales con los ajustes fijos del alcance (Octopus apagado, grafo de código activo, idioma por defecto, planificación atómica activa, Socrática sin cablear, sin `permission_mode`, diez prompts fijos sin palabras clave y la conversación con menos de 5 minutos). Cuenta los caracteres de `additionalContext`.

| Turno | Caracteres |
|---|---:|
| 1 | 3 455 |
| 2 | 297 |
| 3 | 297 |
| 4 | 297 |
| 5 | 297 |
| 6 | 297 |
| 7 | 297 |
| 8 | 297 |
| 9 | 297 |
| 10 | 297 |

- **Acumulado al turno 10:** 6 128 caracteres.
- **Bootstrap del turno 1 (primera sección):** 1 303 caracteres. Contiene `ToolSearch`, y la línea `select:` mide 1 001 caracteres. Los otros ~300 son la cabecera y las líneas que piden `get_context()` y `get_plan_context()`.
- **Turnos 2 a 10:** los 297 caracteres son el recordatorio de modo plan, que en dialecto `json` se emite en cada turno.
- Esta medición reproduce la 4.1 (memoria 2362) con un script versionado.

## Umbrales de C-07 derivados

- Bootstrap de Codex: 350 caracteres como máximo.
- Turno 1: debe bajar al menos 1 303 − 350 = **953** caracteres, es decir, quedar en 2 502 o menos.
- Turnos 2 a 10: 0 caracteres de recordatorio, 9 × 297 = **2 673** menos.
- Acumulado al turno 10: debe bajar al menos 953 + 2 673 = **3 626** caracteres, es decir, quedar en 2 502 o menos.
- El aviso de guardado y la sección de Socrática no aparecen en esta medición y no deben aparecer en la del «después».
