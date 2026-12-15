#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

gom_bin="${GOM:-}"
if [ -z "$gom_bin" ]; then
  if command -v gom >/dev/null 2>&1; then
    gom_bin=$(command -v gom)
  else
    gom_bin="$(go env GOPATH)/bin/gom"
  fi
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

git rev-parse HEAD
mkdir -p "$tmp/bin"
GOWORK=off GOBIN="$tmp/bin" go install ./...
"$tmp/bin/selfish" --help >/dev/null

packages=(pkg/commithistory/timeutil pkg/commithistory/history pkg/commithistory internal .)
for pkg in "${packages[@]}"; do
  "$gom_bin" fmt --check "$pkg"
  "$gom_bin" check "$pkg"
  "$gom_bin" test "$pkg"
done

go mod tidy
make test
go test ./...
git diff --exit-code HEAD
test -z "$(git status --porcelain --untracked-files=all)"
