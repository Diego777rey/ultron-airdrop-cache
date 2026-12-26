#!/usr/bin/env bash
# Imprime la próxima versión según los commits desde el último tag:
#   feat!: o BREAKING CHANGE -> mayor, feat: -> menor, cualquier otro -> parche.
# No imprime nada si el commit actual ya tiene versión.
set -euo pipefail

es_version='^v[0-9]+\.[0-9]+\.[0-9]+$'
if git tag --points-at HEAD | grep -qE "$es_version"; then
  exit 0
fi
ultimo=$(git tag --merged HEAD --sort=-v:refname | grep -E "$es_version" | head -n1 || true)
if [[ -z "$ultimo" ]]; then
  echo v1.0.0
  exit 0
fi

IFS=. read -r mayor menor parche <<< "${ultimo#v}"
mensajes=$(git log --format=%B "$ultimo..HEAD")
if grep -qE '^[a-z]+(\([^)]*\))?!:|^BREAKING CHANGE:' <<< "$mensajes"; then
  echo "v$((mayor + 1)).0.0"
elif grep -qE '^feat(\([^)]*\))?:' <<< "$mensajes"; then
  echo "v$mayor.$((menor + 1)).0"
else
  echo "v$mayor.$menor.$((parche + 1))"
fi
