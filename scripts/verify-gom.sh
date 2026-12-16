#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -d ../gom/.git ]; then
  echo "missing sibling gom clone: clone https://github.com/podhmo/gom.git as ../gom" >&2
  exit 1
fi
gom_repo=$(cd ../gom && pwd)
gom_commit=$(git -C "$gom_repo" rev-parse HEAD)

gom_bin="${GOM:-}"
if [ -z "$gom_bin" ]; then
  if command -v gom >/dev/null 2>&1; then
    gom_bin=$(command -v gom)
  else
    gom_bin="$(go env GOPATH)/bin/gom"
  fi
fi

if [[ "$gom_bin" != /* ]]; then
  if resolved_gom=$(command -v "$gom_bin" 2>/dev/null); then
    gom_bin="$resolved_gom"
  fi
fi
if [[ "$gom_bin" != /* ]]; then
  gom_bin="$(cd "$(dirname "$gom_bin")" && pwd)/$(basename "$gom_bin")"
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
./scripts/compare-cli.sh
git diff --exit-code HEAD
test -z "$(git status --porcelain --untracked-files=all)"

git clone --quiet "$gom_repo" "$tmp/gom"
git -C "$tmp/gom" checkout --quiet "$gom_commit"

clone_dir="$tmp/clean-checkout"
git clone --quiet . "$clone_dir"
(
  cd "$clone_dir"
  git checkout --quiet HEAD
  git ls-files '*.gom' | while read -r f; do
    rm -f "${f%.gom}.go" "${f%.gom}__internal_test.go"
  done
  for pkg in "${packages[@]}"; do
    "$gom_bin" build "$pkg" >/dev/null
  done
  for pkg in "${packages[@]}"; do
    "$gom_bin" test "$pkg" >/dev/null
  done
  git diff --exit-code HEAD
  test -z "$(git status --porcelain --untracked-files=all)"
)
