#!/usr/bin/env bash
# HCD-089: comprueba con el binario real que `mem hcd start` sugiere la rama de
# trabajo en una rama protegida y `git init` en una carpeta sin git. Todo ocurre
# en directorios temporales con HOME y GOMEMORY_DATA_HOME aislados.
set -euo pipefail

repo_root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

(cd "$repo_root" && go build -o "$work/mem" ./infrastructure)
export HOME="$work/home" GOMEMORY_DATA_HOME="$work/data" GOMEMORY_NO_UPDATE_CHECK=1
mkdir -p "$HOME" "$work/repo" "$work/nogit"

cd "$work/repo"
git init -q -b main
git -c user.email=t@t -c user.name=t commit -q --allow-empty -m init
out=$("$work/mem" hcd start --kind fix --lane fast --title "Prueba real" --why w --intent i --json)
echo "repo en main: $out" | grep -o '"warnings":\[[^]]*\]'
echo "$out" | grep -qF "git switch -c 'bugfix/HCD-001-prueba-real'" || { echo "FALTA la sugerencia de rama"; exit 1; }
"$work/mem" settings --protected-branches=trunk >/dev/null
out=$("$work/mem" hcd show --json)
if echo "$out" | grep -q 'git switch -c'; then echo "con --protected-branches=trunk, main no debe avisar"; exit 1; fi
echo "main con protected_branches=trunk: sin aviso de rama"

cd "$work/nogit"
out=$("$work/mem" hcd start --kind feature --lane fast --title "Sin git" --why w --intent i --json)
echo "sin git: $out" | grep -o '"warnings":\[[^]]*\]'
echo "$out" | grep -q 'git init' || { echo "FALTA la propuesta de git init"; exit 1; }
echo "OK"
