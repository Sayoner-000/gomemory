# Configuration reference

Settings are per project. Change them with `mem settings` or from the interactive
TUI; `mem settings --show` prints the live values for the current project.

| Setting | Default | Description |
| :--- | :--- | :--- |
| `language` | `"es"` | Active language for CLI hints and agent protocol templates (`"es"` or `"en"`). Change on the fly with `mem lang [es\|en]` or `mem settings --lang <code\|es\|en>` |
| `budget` | `24000` | Max characters returned by `get_context` |
| `compact_threshold` | `48000` | Context size that triggers compaction guidance |
| `compact_agent_notice` | `false` | Remind the agent to persist pending decisions when the compaction threshold is reached |
| `dedup_window_days` | `7` | Deduplication window |
| `synapse_disabled` | `false` | Disable automatic memory relationships |
| `atomic_plan_disabled` | `false` | Disable atomic planning |
| `plan_guard_disabled` | `false` | Disable the deterministic plan-shape guard (`mem hook plan-guard`). See [`AGENT-INTEGRATION.md`](AGENT-INTEGRATION.md) |
| `code_graph_disabled` | `false` | Disable the optional external code-graph provider entirely |
| `code_graph_providers` | *(none)* | Ordered list of external code-graph provider commands (priority fallback) |
| `review_max_fix_rounds` | `2` | Round budget for `mem review` fix/re-judgment cycles |
| `review_auto_fix_severities` | `["CRITICAL","HIGH"]` | Severities eligible for automatic correction without explicit authorization |
| `update_check_disabled` | `false` | Turn off the new-version notice and its background check (no network calls). `GOMEMORY_NO_UPDATE_CHECK=1` does the same for every project |
| `octopus_enabled` | `false` | Opt-in Octopus AAR adaptive agent router, which decides whether to run work inline or delegate it. When off, it registers no MCP tools, adds no protocol text and records no telemetry |
| `theme` | *(unset)* | TUI appearance: `dark`, `light`, `matrix` or `auto`. See [`CONSOLE-THEMES.md`](CONSOLE-THEMES.md) |
| `auto_approve` / `auto_approve_tools` | `false` / *(derived)* | Auto-approve gomemory's MCP tools in the agent; `forget_memory` is never included |
| `speckit_context_disabled` | `false` | Disable the memory-history summary injected into `/speckit-specify` |
| `code_graph_command` | *(none)* | Legacy single provider binary; superseded by `code_graph_providers` |
| `context_index_mode` | `false` | Emit context as an index (protocol + one line per memory); details on demand with `get_memory(id)` |
| `context_compression_level` | `structural` | `none`, `structural` or `max`. `mem install` writes `max` only in projects without prior settings. The legacy `context_compression_disabled: true` means `none` when the level is unset |
| `tool_output_compression` | `false` | Opt-in hook that compresses the agent's tool outputs (run `mem install` after changing it) |
| `concise_output_directive` | `false` | Add a concise-answers directive to the volatile part of the context |
| `hcd_git_flow` | `off` | Git policy of the HCD ceremony (since v2.73.0): `off` (no Git notices; `data.git` stays available), `batch` (reminds you to integrate the batch with `gitlab-release` on close) or `per-unit` (protected-branch notices on `start` and before edits, plus a selective commit and push proposal on `close`). Set with `mem settings --hcd-git-flow` |
| `protected_branches` | `main`, `master`, `develop` | Protected branches reported in `data.git`. With `hcd_git_flow=per-unit`, HCD also suggests a work branch when the active unit is on one of them. Set with `mem settings --protected-branches=a,b`; an empty value restores the defaults |
| `compression_min_tokens` · `compression_originals_ttl_days` · `compression_originals_max_mb` · `compression_adaptive_threshold_pct` | `64` · `7` · `256` · `20` | Compression engine limits (`0` = factory value; the originals store never goes below 8 MB) |
| `usage_window_tokens` | *(unset)* | Reference window for the estimated percentage in `mem usage`; you provide it, it is never inferred |
| `review_fix_authorized` | `true` | Whether new reviews may record corrections at all; frozen into each review when it starts |
| `octopus_max_subagents` · `octopus_max_parallel` · `octopus_max_depth` · `octopus_max_retries` | `4` · `3` · `1` · `1` | Octopus AAR limits (`0` = factory value) |
| `octopus_main_agent_pct` · `octopus_delegation_pct` · `octopus_validation_pct` | `55` · `30` · `15` | Session budget split; if they do not add up to 100 the factory split applies |
| `socratica_interception` / `socratica_interception_unverified` | *(none)* | Per-agent automatic interception (`claude`, `codex`, `opencode`), and whether it was enabled with `--unverified`. Changed only via `mem socratica on`/`off` or the TUI, never via MCP |
| `socratica_private` | `false` | Private mode: no Socratica history for the project |
| `socratica_history_limit` | `20` | Refinements kept per agent (1–1000) |
| `socratica_generators` | `["claude","codex","opencode"]` | Enabled harnesses; each new CLI/TUI flow asks you to choose one for refinement and approved execution, without automatic fallback |
| `socratica_generator_timeout_seconds` · `socratica_query_timeout_ms` | `120` · `5000` | Generator timeout and per-query store timeout (minimum 100 ms) |

`agents` and `agent_scope` are written by `mem install` to remember your selection. The `context_default_budget`, `context_min_relevance`, `context_max_items` and `context_dedup_disabled` keys are reserved but not read yet: `mem pack build` always takes `--task`/`--max-tokens` explicitly. An invalid `socratica_*` value fails fast with the key and value instead of being replaced by a default.
