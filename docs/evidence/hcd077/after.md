# HCD-077 · Medición del «después»

Fecha: 2026-12-04 · binario construido desde el árbol de HCD-077 (`go build -o /tmp/mem-hcd077 ./infrastructure`, se identifica como `gomemory 2.63.0`). Script y ajustes fijos: los mismos de `before.md` (`docs/evidence/hcd077/measure.sh`).

## Comparación

| Turno | Antes (`--emit=json`, 2.63.0 instalado) | Después (`--emit=json --agent codex`) |
|---|---:|---:|
| 1 | 3 455 | 2 375 |
| 2 a 10 (cada uno) | 297 | 0 |
| **Acumulado al turno 10** | **6 128** | **2 375** |

- Bootstrap del turno 1: de 1 303 caracteres (con `ToolSearch` y una línea `select:` de 1 001) a 223, sin `ToolSearch` ni `select:`.
- Mismo binario nuevo sin `--agent codex` (`--emit=json`): acumulado 6 128 y bootstrap de 1 303, idéntico al «antes». Los hooks no migrados y los demás agentes no cambian.
- Ni el aviso de guardado ni la sección de Socrática aparecen en ninguna de las dos mediciones.

## Umbrales de C-07

| Umbral | Exigido | Medido | Resultado |
|---|---|---|---|
| Bootstrap de Codex | ≤ 350 | 223 | cumple |
| Bajada del turno 1 | ≥ 953 | 3 455 − 2 375 = 1 080 | cumple |
| Recordatorio en los turnos 2 a 10 | 0 | 0 | cumple |
| Bajada del acumulado al turno 10 | ≥ 3 626 | 6 128 − 2 375 = 3 753 | cumple |

## Conclusión

Con el hook migrado, el «después» cumple todos los umbrales de C-07. En una sesión de Codex, el primer prompt ahorra 1 080 caracteres y cada prompt posterior sin palabra clave ahorra 297. Los prompts que piden un plan por palabra clave siguen recibiendo el recordatorio (297 caracteres), como mucho una vez cada 10 prompts. Esta medición no cubre ese caso, porque usa prompts fijos sin palabras clave.
