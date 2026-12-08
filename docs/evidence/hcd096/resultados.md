# Evidencia A/B en Codex — HCD-096 (C-11)

- **Fecha:** 2026-12-08
- **Commit fijo del worktree:** `834b10e4817fa29ebc05de77a6447a4bd7f2a0cb` (compilación de `mem` desde la rama `feature/HCD-096-recuperacion-de-codigo-acotada-en-origen`)
- **Cliente:** `codex-cli 0.167.0` (`codex exec --skip-git-repo-check --sandbox read-only`)
- **Modelo y configuración común:** `model = "gpt-6.1-sol"`, `model_reasoning_effort = "low"`, `[features] hooks = false`, `CODEX_HOME` temporal distinto por corrida, `GOMEMORY_DATA_HOME` aislado en temporal; credenciales copiadas solo durante la corrida y retiradas al terminar.
- **Tarea fija:** «¿quién llama a resetDeliveries y a Provider.Refresh?» (sin consola ni lectura de archivos).
  - Variante A (`get_symbol`): solo `mcp_servers.gomemory` con `[mcp_servers.gomemory.tools.get_symbol] approval_mode = "approve"` (como configura `mem setup`).
  - Variante B (`codegraph_explore`): solo `mcp_servers.codegraph` (`codegraph serve --mcp --no-watch --no-telemetry`).
- **Métrica:** `last_token_usage.input_tokens` de cada evento `token_count` del rollout JSONL de Codex (suma bruta de tokens de entrada por petición y pico máximo de la sesión; no es facturación directa por caché de prefijo).

## Resultados por corrida

| Variante | Corrida | Peticiones | Secuencia `input_tokens` | Pico | Total acumulado |
|---|---:|---:|---|---:|---:|
| `get_symbol` (HCD-096) | 1 | 3 | `16853, 18497, 19100` | 19.100 | 54.450 |
| `get_symbol` (HCD-096) | 2 | 3 | `16853, 26899, 27537` | 27.537 | 71.289 |
| `get_symbol` (HCD-096) | 3 | 3 | `16853, 18490, 19093` | 19.093 | 54.436 |
| **Media `get_symbol`** | — | **3,0** | — | **21.910** | **60.058** |
| `codegraph_explore` | 1 | 5 | `16858, 18936, 24207, 31169, 32308` | 32.308 | 123.478 |
| `codegraph_explore` | 2 | 6 | `16858, 18938, 24205, 32085, 36220, 38712` | 38.712 | 167.018 |
| `codegraph_explore` | 3 | 6 | `16858, 18937, 24227, 31914, 37876, 38513` | 38.513 | 168.325 |
| **Media `codegraph_explore`** | — | **5,7** | — | **36.511** | **152.940** |

## Resumen comparativo

- **Pico medio (`input_tokens`):** `get_symbol` 21.910 frente a `codegraph_explore` 36.511 (**−14.601 tokens; −40,0 %**).
- **Total acumulado medio (`input_tokens`):** `get_symbol` 60.058 frente a `codegraph_explore` 152.940 (**−92.882 tokens; −60,7 %**).
- **Peticiones medias:** 3,0 frente a 5,7.
- **Nota sobre la corrida 2 de `get_symbol`:** la segunda petición saltó a 26.899 porque Codex descubrió el esquema completo del servidor `gomemory` antes de invocar la tool; aun así quedó 4.771 tokens por debajo del mejor pico de `codegraph_explore`.

## Llamadores identificados

- **`resetDeliveries`:** todas las corridas de ambas variantes (6/6) identificaron los 5 llamadores: `hookPreCompact`, `hookPostCompact`, `entregaContextoDeArranqueLimit`, `TestHCD001CompactionReset` y `TestHCD002FullAndCompaction`.
- **`Provider.Refresh`:** todas las corridas de `get_symbol` (3/3) y la corrida 1 de `codegraph_explore` identificaron los 2 llamadores directos (`TestLiveCodeGraph_RefrescaIndiceInstalado` y `TestRefresh_InicializaAutonomamenteProyectoNuevo`). Las corridas 2 y 3 de `codegraph_explore` hicieron 1–2 rondas adicionales para localizar también la invocación indirecta vía interfaz desde `RefreshAllWithInternal`.

## Tamaño de salida (C-04)

- `get_symbol(resetDeliveries)` sobre `codegraph`: **935 caracteres** (verificado en `TestHCD096GetSymbolTamano`), por debajo del umbral de 1.200 caracteres y frente a 849 del índice propio y 2.068 de `codegraph_explore` con un símbolo.
