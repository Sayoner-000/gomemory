#!/usr/bin/env bash
# HCD-077 · Monta la sonda aislada de permission_mode en Codex.
#
# Uso: setup.sh <approval_policy> [puerto]
# Crea /tmp/hcd077-probe con:
#   codex-home/  CODEX_HOME propio (config.toml de la sonda, sin credenciales reales)
#   home/        HOME propio para el servidor MCP y los hooks de gomemory
#   work/        proyecto temporal (git) con Octopus activo en .memory/settings.json
# Nunca escribe en ~/.codex ni en ~/.memory.
set -euo pipefail

POLICY=${1:?approval_policy (never|on-request)}
PORT=${2:-18977}
HERE=$(cd "$(dirname "$0")" && pwd)
D=${HCD077_PROBE_DIR:-/tmp/hcd077-probe}

case "$D" in
  "$HOME"/.codex*|"$HOME"/.memory*) echo "directorio de sonda no permitido: $D" >&2; exit 2 ;;
esac

rm -rf "$D"
mkdir -p "$D/codex-home" "$D/home/.memory" "$D/work/.memory"
MEM=$(command -v mem)

cat > "$D/codex-home/config.toml" <<EOF
model = "probe"
model_provider = "probe"
approval_policy = "$POLICY"
sandbox_mode = "read-only"

[model_providers.probe]
name = "probe"
base_url = "http://127.0.0.1:$PORT/v1"
env_key = "PROBE_API_KEY"
wire_api = "responses"

[features]
hooks = true

[mcp_servers.gomemory]
command = "$MEM"
args = ["mcp"]
env = { HOME = "$D/home" }

[mcp_servers.gomemory.tools.get_context]
approval_mode = "approve"

[mcp_servers.gomemory.tools.octopus_route_task]
approval_mode = "approve"

[[hooks.UserPromptSubmit]]
[[hooks.UserPromptSubmit.hooks]]
command = "$HERE/capture.sh"
type = "command"
EOF

cd "$D/work"
git init -q
printf 'x\n' > a.txt
git add a.txt
git -c user.email=hcd077@example.invalid -c user.name=hcd077 commit -qm init
printf '{"octopus_enabled":true}\n' > .memory/settings.json
# Marca temporal para comprobar después que nada se escribió en ~/.codex ni ~/.memory.
touch "$D/start.marker"
printf '%s\n' "$D"
