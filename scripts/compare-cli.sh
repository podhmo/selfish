#!/bin/sh
set -eu

baseline_sha=${SELFISH_BASELINE_SHA:-ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40}
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/selfish-compare.XXXXXX")
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

mkdir -p "$tmp/baseline-src" "$tmp/baseline" "$tmp/candidate"
git -C "$root" archive "$baseline_sha" | tar -x -C "$tmp/baseline-src"

(
  cd "$tmp/baseline-src"
  GOWORK=off CGO_ENABLED=0 go build -o "$tmp/baseline/selfish" .
)
(
  cd "$root"
  GOWORK=off CGO_ENABLED=0 go build -o "$tmp/candidate/selfish" .
)

printf 'baseline: %s (%s)\n' "$baseline_sha" "$tmp/baseline/selfish"
printf 'candidate: %s\n' "$tmp/candidate/selfish"
SELFISH_COMPARE_BASELINE="$tmp/baseline/selfish" \
SELFISH_COMPARE_CANDIDATE="$tmp/candidate/selfish" \
  go test ./cliverify -count=1 -v
