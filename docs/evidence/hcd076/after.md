# HCD-076 · Medición después del cambio

Fecha: 2026-12-03 · binario construido del árbol de trabajo (`/tmp/mem-hcd076`, `gomemory 2.62.2`) · `codex-cli 0.167.0`. Mismo proyecto y `HOME` temporales que la línea base (`/tmp/hcd076-base.MTjWg8`) y mismos payloads.

## Arranque (`session-start`)

| Caso | Caracteres |
|---|---:|
| Línea base (tarea 1, comando sin `--agent`) | 2 235 |
| Después, `--agent codex`, sin `codex_context_budget` | 2 863 |
| Después, sin `--agent` (Claude Code y otros), con `codex_context_budget: 1500` | 2 863 |
| Después, `--agent codex`, con `codex_context_budget: 1500` | 368 |

- La diferencia 2 235 → 2 863 no la causa el cambio: entre ambas mediciones el proyecto temporal acumuló sesiones de los propios hooks. La comparación válida es entre filas de la misma medición: sin ajuste, Codex recibe lo mismo que los demás agentes (2 863 = 2 863), y el ajuste no afecta a quien no se identifica como Codex.
- Con `codex_context_budget: 1500` el arranque de Codex queda en 368 caracteres (≤ 1 500). `FitHookOutput` recorta por párrafos y, con un presupuesto tan bajo, deja sobre todo el aviso de recorte; el presupuesto debe elegirse con la cifra real del proyecto delante.
- `user-prompt-submit` no cambia (3 455 caracteres): la instrucción `ToolSearch` para Claude Code sigue llegando a Codex; queda fuera del alcance aprobado.

## Bash por `codex-shell`

| Muestra | Original | Antes (0.167.0 sin admitir) | Después |
|---|---:|---:|---:|
| A · salida repetitiva `go test -v` | 63 493 | sin salida (llega entera) | sin salida: el motor no omite nada con referencia (llega entera) |
| B · `git log -p -n 3 -- domain` | 29 818 | sin salida (llega entera) | `stopReason` de 28 114 caracteres con referencia recuperable (−5,7 %), `continue: false` |

## Conclusión

- Ahorro observado en Bash: modesto (−5,7 % en la muestra heterogénea, 0 % en la repetitiva). Además Codex ya recorta cada salida de `exec_command` a unos 10 000 tokens antes del hook, lo que acota el ahorro por llamada.
- Ahorro en el arranque: solo si la persona fija `codex_context_budget`; sin el ajuste no cambia nada (decisión 1A).
- No se afirma una mejora mayor que la medida. La mayor parte evitable observada en Codex es la instrucción `ToolSearch` de `user-prompt-submit` (3 455 caracteres por sesión), candidata a otra unidad.
