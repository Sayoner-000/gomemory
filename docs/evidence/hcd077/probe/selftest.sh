#!/usr/bin/env bash
# HCD-077 · Autocomprobación del arnés de la sonda (no lanza Codex).
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
export HCD077_PROBE_DIR=${HCD077_PROBE_DIR:-$(mktemp -d)/hcd077-probe}
D=$HCD077_PROBE_DIR

for f in setup.sh capture.sh server.py drive_tui.py; do
  test -f "$HERE/$f" || { echo "falta $f"; exit 1; }
done

bash "$HERE/setup.sh" never >/dev/null

# Aislamiento: CODEX_HOME y HOME de la sonda no son los reales.
test "$(cd "$D/codex-home" && pwd -P)" != "$(cd ~/.codex 2>/dev/null && pwd -P || echo none)" || { echo "CODEX_HOME real"; exit 1; }
test "$(cd "$D/home" && pwd -P)" != "$(cd ~ && pwd -P)" || { echo "HOME real"; exit 1; }
grep -q "HOME = \"$D/home\"" "$D/codex-home/config.toml" || { echo "el servidor MCP no usa el HOME de la sonda"; exit 1; }
grep -q 'approval_policy = "never"' "$D/codex-home/config.toml" || { echo "falta approval_policy"; exit 1; }
grep -q "$HERE/capture.sh" "$D/codex-home/config.toml" || { echo "falta el hook de captura"; exit 1; }
grep -q '"octopus_enabled":true' "$D/work/.memory/settings.json" || { echo "falta Octopus en el proyecto"; exit 1; }

# El hook de captura guarda el payload y no inyecta nada.
out=$(printf '{"hook_event_name":"UserPromptSubmit","permission_mode":"default"}' | sh "$HERE/capture.sh")
test "$out" = "{}" || { echo "capture.sh no responde {}"; exit 1; }
grep -q '"permission_mode":"default"' "$D/payloads.ndjson" || { echo "capture.sh no guardó el payload"; exit 1; }

# drive_tui.py acepta la secuencia de cambio de modo.
python3 "$HERE/drive_tui.py" --help | grep -q -- '--keys' || { echo "drive_tui.py sin --keys"; exit 1; }
python3 -c "import ast,sys; ast.parse(open('$HERE/server.py').read())"

rm -rf "$D"
echo "selftest ok"
