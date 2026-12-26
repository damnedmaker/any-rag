#!/usr/bin/env bash
# Runs the fenced code blocks tagged "sh ci" (or "sh $QUICKSTART_TAG") of the
# given Markdown files, in order, so the quickstarts cannot drift from the CLI.
# Blocks run in a scratch copy of examples/ (databases never land in the repo) with any-rag on PATH.
# Every command of a block counts, not only the last one of a pipeline: a
# server that exits non-zero before a grep downstream sees its output fails
# the block (pipefail), as does a failing command substitution
# (inherit_errexit).
# Usage: scripts/docs-quickstart.sh <any-rag binary> <file.md>...
set -euo pipefail
tag=${QUICKSTART_TAG:-ci}
bin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
shift
repo=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin"
ln -s "$bin" "$work/bin/any-rag"
cp -R "$repo/examples" "$work/examples"
export PATH="$work/bin:$PATH"
# ci.yml names its pages one by one. Step 3 of the docs path uses the database
# of step 1, so it runs right after it.
pages=()
for md in "$@"; do
  pages+=("$md")
  if [ "$md" = docs/quickstart/local-cli.md ]; then pages+=(docs/quickstart/links.md); fi
done
for md in "${pages[@]}"; do
  awk -v open="\`\`\`sh $tag" '$0 == open {on=1; next} /^```$/{on=0} on' "$md" >"$work/body.sh"
  [ -s "$work/body.sh" ] || { echo "no 'sh $tag' blocks in $md" >&2; exit 1; }
  { echo 'set -euo pipefail; shopt -s inherit_errexit'; cat "$work/body.sh"; } >"$work/block.sh"
  echo "== $md" >&2
  (cd "$work" && bash -x "$work/block.sh")
done
