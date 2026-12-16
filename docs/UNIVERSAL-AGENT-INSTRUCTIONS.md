# Universal Agent Instructions

GoMemory ships a portable operating baseline for coding agents. Its canonical,
embedded source is
[`infrastructure/templates/universal-agent-instructions.md`](../infrastructure/templates/universal-agent-instructions.md).

The baseline arrives as a pinned document in the session context (`get_context`
and the session-start hook). GoMemory does not write it to `AGENTS.md`,
`CLAUDE.md` or any other instruction file; `mem setup-mcp --scope global`
removes, with a backup next to the file, the blocks that older versions left
there.

The baseline is small on purpose. It covers authority, evidence, progressive
context, minimal tool use, delegation, proportional validation, safety and
clear reporting, and it assumes no vendor or runtime.

The GoMemory protocol is a separate layer that covers MCP tools, persistence,
session handling, privacy and optional Octopus routing. Project rules are
another pinned document (`mem docs show rules`) delivered through
`get_context`; they take precedence over the baseline only where they carry
concrete local evidence.

Hooks and the OpenCode plugin inject only dynamic context and do not repeat the
baseline on every turn.
