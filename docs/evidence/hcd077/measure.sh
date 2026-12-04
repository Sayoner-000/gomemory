#!/usr/bin/env bash
# HCD-077 · Medición del additionalContext de user-prompt-submit en Codex.
#
# Uso: measure.sh <binario-mem> [flags extra del hook...]
#   antes:   measure.sh ./mem-2.63.0 --emit=json
#   después: measure.sh ./mem         --emit=json --agent codex
#
# Proyecto y HOME temporales; ajustes fijos (alcance de HCD-077): Octopus
# apagado, grafo de código activo, idioma por defecto, planificación atómica
# activa, Socrática sin cablear (proyecto sin memoria inicializada), sin
# permission_mode en el payload, diez prompts fijos sin palabras clave y la
# conversación con menos de 5 minutos (el aviso de guardado no puede salir).
# Cuenta los caracteres (runas) de additionalContext; 0 si la salida es {}.
set -euo pipefail

MEM=${1:?binario de mem}
shift
FLAGS=("$@")

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
export HOME="$WORK/home"
mkdir -p "$HOME/.memory"
PROJ="$WORK/proj"
mkdir -p "$PROJ/.memory"
cd "$PROJ"
git init -q
printf 'x\n' > a.txt
git add a.txt
git -c user.email=hcd077@example.invalid -c user.name=hcd077 commit -qm init
printf '{"octopus_enabled":false,"code_graph_disabled":false,"atomic_plan_disabled":false}\n' > .memory/settings.json

prompts=(
  "revisa el modulo de hooks"
  "explica fitPromptSections"
  "corre los tests"
  "arregla el fallo del test"
  "renombra la variable"
  "sigue"
  "haz commit"
  "resume lo hecho"
  "ahora mide los caracteres"
  "cierra"
)

count() {
  python3 -c '
import sys, json
raw = sys.stdin.read().strip()
if raw in ("", "{}"):
    print(0); sys.exit()
print(len(json.loads(raw)["hookSpecificOutput"]["additionalContext"]))'
}

bootstrap_chars() {
  python3 -c '
import sys, json
raw = sys.stdin.read().strip()
t = "" if raw in ("", "{}") else json.loads(raw)["hookSpecificOutput"]["additionalContext"]
# El bootstrap es la primera sección: termina en el primer separador en blanco.
head = t.split("\n\n", 1)[0]
toolsearch = "ToolSearch" in head
select = sum(len(l) for l in head.splitlines() if l.startswith("select:"))
print(len(head), toolsearch, select)'
}

echo "| Turno | Caracteres |"
echo "|---|---:|"
total=0
for i in "${!prompts[@]}"; do
  payload=$(printf '{"session_id":"hcd077","cwd":"%s","hook_event_name":"UserPromptSubmit","prompt":"%s"}' "$PROJ" "${prompts[$i]}")
  out=$(printf '%s' "$payload" | "$MEM" hook user-prompt-submit "${FLAGS[@]}" 2>/dev/null)
  n=$(printf '%s' "$out" | count)
  if [ "$i" -eq 0 ]; then
    read -r blen bts bsel < <(printf '%s' "$out" | bootstrap_chars)
  fi
  total=$((total + n))
  echo "| $((i + 1)) | $n |"
done
echo
echo "Acumulado al turno 10: $total"
echo "Bootstrap (primera sección del turno 1): $blen caracteres · ToolSearch: $bts · líneas select: $bsel caracteres"
echo "mem: $("$MEM" --version) · flags: ${FLAGS[*]}"
