#!/bin/sh
# HCD-077 · Hook UserPromptSubmit de la sonda: guarda el payload y no inyecta nada.
D=${HCD077_PROBE_DIR:-/tmp/hcd077-probe}
payload=$(cat)
printf '%s\n' "$payload" >> "$D/payloads.ndjson"
printf '{}'
