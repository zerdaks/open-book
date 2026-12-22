#!/usr/bin/env bash
# Print the outline in the last commit, or nothing if it has none.
# Usage: show.sh [fresh], where fresh ignores the last commit's outline
set -euo pipefail

if [[ $# -gt 0 && $* != fresh ]]; then
  echo "usage: show.sh [fresh]" >&2
  exit 2
fi

if [[ $# -eq 0 ]] && git cat-file -e HEAD:docs/outline.yaml 2>/dev/null; then
  git show HEAD:docs/outline.yaml
fi
