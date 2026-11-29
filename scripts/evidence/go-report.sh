#!/usr/bin/env bash
# Run a Go module's tests and produce evidence for one issue:
#   docs/evidence/generated/issue-<N>-<name>.md   acceptance table to paste into the doc
#   docs/evidence/img/issue-<N>-<name>.png        terminal screenshot of the acceptance tests
#
#   scripts/evidence/go-report.sh 4 api
#
# Exits non-zero if any acceptance test for the issue failed or none ran.
set -euo pipefail

[ $# -eq 2 ] || { echo "usage: $0 <issue> <go-module-dir>" >&2; exit 2; }
issue=$1 mod=$2
root=$(git rev-parse --show-toplevel)
name=$(basename "$mod")
gen="$root/docs/evidence/generated"
img="$root/docs/evidence/img"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$gen" "$img"

(cd "$root/tools/evidence" && go build -o "$tmp/evidence" ./cmd/evidence)
commit=$(git -C "$root" rev-parse --short HEAD)
if ! git -C "$root" diff --quiet HEAD -- "$mod"; then commit="$commit + uncommitted changes"; fi

cmd="cd $mod && go test -race -count=1 ./..."
(cd "$root/$mod" && go test -race -count=1 -json ./... > "$tmp/test.json") || true

status=0
size=$("$tmp/evidence" report -issue "$issue" -cmd "$cmd" -commit "$commit" \
  -md "$gen/issue-$issue-$name.md" -html "$tmp/report.html" < "$tmp/test.json") || status=$?
size=$(echo "$size" | tail -1)
"$root/scripts/evidence/shoot.sh" "$tmp/report.html" "$img/issue-$issue-$name.png" "$size" >/dev/null

echo "table:      docs/evidence/generated/issue-$issue-$name.md"
echo "screenshot: docs/evidence/img/issue-$issue-$name.png"
exit $status
