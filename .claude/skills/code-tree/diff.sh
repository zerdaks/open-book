#!/usr/bin/env bash
# Build the tree from the staged code into docs/, and print how it changed since
# the last commit's tree.
# Usage: diff.sh [fresh], where fresh ignores the last commit's outline
set -euo pipefail

if [[ $# -gt 0 && $* != fresh ]]; then
  echo "usage: diff.sh [fresh]" >&2
  exit 2
fi

root=$(git rev-parse --show-toplevel)
cd "$root"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go_files=(-- '*.go' go.mod go.sum)
if ! git diff --quiet "${go_files[@]}" ||
  [[ -n $(git ls-files --others --exclude-standard "${go_files[@]}") ]]; then
  echo "diff.sh: unstaged Go changes; git add or stash them first" >&2
  exit 1
fi
code=$(git write-tree) # the staged code
out=$root/docs
if [[ $# -eq 0 ]] && git cat-file -e HEAD:docs/outline.yaml 2>/dev/null &&
  git cat-file -e HEAD:docs/tree.yaml 2>/dev/null; then
  git show HEAD:docs/tree.yaml >"$tmp/old.yaml"
else
  : >"$tmp/old.yaml" # no outline yet, or fresh: every command is new
fi

# Copy the code out and list its calls. A failed build stops here, before
# anything is written.
git archive --prefix=src/ "$code" | tar -x -C "$tmp"
(cd "$tmp/src" && callgraph -algo=vta -format $'{{.Caller}}\t{{.Line}}\t{{.Callee}}' ./...) >"$tmp/calls.txt"

# Write calls.tsv and tree.yaml.
mkdir -p "$out"
code-tree tree --out "$out" <"$tmp/calls.txt"

# Print the changes, each changed command whole. git diff exits 1 when the
# files differ, which is not a failure here.
cd "$tmp"
git diff --no-index --no-color --no-ext-diff --unified=0 --function-context \
  old.yaml "$out/tree.yaml" || [[ $? -eq 1 ]]
