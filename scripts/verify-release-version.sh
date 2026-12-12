#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || ! $1 =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$ ]]; then
  printf 'Uso: bash scripts/verify-release-version.sh vX.Y.Z\n' >&2
  exit 1
fi

tag=$1
host=$(uname -s)/$(uname -m)
case "$host" in
  Darwin/arm64)
    asset=mem_darwin_arm64.tar.gz
    checksum=(shasum -a 256 -c -)
    ;;
  Linux/x86_64|Linux/aarch64)
    case "$host" in
      Linux/x86_64) asset=mem_linux_amd64.tar.gz ;;
      Linux/aarch64) asset=mem_linux_arm64.tar.gz ;;
    esac
    checksum=(sha256sum -c -)
    ;;
  *)
    printf 'Plataforma no compatible: %s. Usa macOS arm64 o Linux amd64/arm64.\n' "$host" >&2
    exit 1
    ;;
esac
work=$(mktemp -d "${TMPDIR:-/tmp}/gomemory-release.XXXXXX")
trap 'rm -rf -- "$work"' EXIT
(
  cd "$work"
  if ! gh release download "$tag" --repo Sayoner-000/gomemory --pattern "$asset" --pattern checksums.txt; then
    printf 'No se pudo descargar %s y checksums.txt de %s.\n' "$asset" "$tag" >&2
    exit 1
  fi

  digest=
  matches=0
  if [[ -f checksums.txt ]]; then
    while read -r hash name || [[ -n $hash || -n $name ]]; do
      if [[ ${name#\*} == "$asset" ]]; then
        digest=$hash
        matches=$((matches + 1))
      fi
    done < checksums.txt
  fi
  if [[ $matches -ne 1 || ! $digest =~ ^[0-9a-fA-F]{64}$ || ! -f $asset ]]; then
    printf 'No se pudo verificar el SHA-256 de %s para %s: falta el asset o una entrada única válida.\n' "$asset" "$tag" >&2
    exit 2
  fi
  if ! printf '%s  %s\n' "$digest" "$asset" | "${checksum[@]}"; then
    printf 'SHA-256 incorrecto o no verificable para %s (%s).\n' "$asset" "$tag" >&2
    exit 2
  fi

  # Leer solo el miembro mem, sin escribir rutas suministradas por el tar.
  if ! tar -xzOf "$asset" mem > ./mem || ! chmod 700 ./mem; then
    printf 'No se pudo preparar mem desde %s (%s).\n' "$asset" "$tag" >&2
    exit 4
  fi
  expected="gomemory ${tag#v}"
  if observed=$(./mem version </dev/null); then
    if [[ $observed != "$expected" ]]; then
      printf 'Versión incorrecta para %s: esperada [%s]; observada [%s].\n' "$tag" "$expected" "$observed" >&2
      exit 3
    fi
  else
    rc=$?
    printf 'mem version terminó con código %s para %s.\n' "$rc" "$tag" >&2
    exit 4
  fi
  printf '%s: %s\n' "$tag" "$observed"
)
