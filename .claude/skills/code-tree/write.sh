#!/usr/bin/env bash
# Check outline <file> against the tree and save it as docs/outline.yaml.
# Usage: write.sh <file> [fresh], where fresh ignores the last commit's outline
set -euo pipefail

file=$(realpath "$1") # code-tree runs from the repo root
cd "$(git rev-parse --show-toplevel)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The last commit's outline and tree, or an empty map for one it does not have.
git show HEAD:docs/outline.yaml >"$tmp/outline.yaml" 2>/dev/null || echo '{}' >"$tmp/outline.yaml"
git show HEAD:docs/tree.yaml >"$tmp/tree.yaml" 2>/dev/null || echo '{}' >"$tmp/tree.yaml"
[[ ${2-} != fresh ]] || echo '{}' >"$tmp/outline.yaml"

code-tree write docs/outline.yaml "$file" docs/tree.yaml "$tmp/outline.yaml" "$tmp/tree.yaml"
