#!/usr/bin/env bash
set -euo pipefail

if [[ $(awk 'END {print NR}' CLAUDE.md) -gt 35 ]]; then
  echo "ERROR: root CLAUDE.md exceeds 35 lines" >&2
  exit 1
fi

for area in . backend frontend schema docs; do
  for file in "$area/CLAUDE.md" "$area/AGENTS.md"; do
    if [[ ! -s "$file" ]]; then
      echo "ERROR: missing or empty $file" >&2
      exit 1
    fi
    while IFS= read -r link; do
      case "$link" in
        http://*|https://*|\#*) continue ;;
      esac
      if [[ ! -e "$area/${link%%#*}" ]]; then
        echo "ERROR: broken link in $file: $link" >&2
        exit 1
      fi
    done < <(grep -oE '\]\([^)]+\)' "$file" | sed -E 's/^\]\(([^)]+)\)$/\1/')
  done
  if ! grep -Fq '](CLAUDE.md)' "$area/AGENTS.md"; then
    echo "ERROR: $area/AGENTS.md must link to its CLAUDE.md" >&2
    exit 1
  fi
  if [[ "$area" != . ]] && ! grep -Fq "]($area/CLAUDE.md)" CLAUDE.md; then
    echo "ERROR: root CLAUDE.md must link to $area/CLAUDE.md" >&2
    exit 1
  fi
done

echo "OK: CLAUDE.md hierarchy verified"
