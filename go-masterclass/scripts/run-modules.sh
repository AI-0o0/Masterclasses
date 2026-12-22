#!/bin/sh
set -eu
repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
mode="all"
if [ "$#" -gt 0 ]; then mode="$1"; fi
export GOFLAGS=-buildvcs=false
find "$repo_root" -type f -name go.mod -not -path '*/vendor/*' -print | sort | while IFS= read -r mod_file; do
  module_dir="$(dirname "$mod_file")"
  relative="$(printf '%s' "$module_dir" | sed "s|^$repo_root/||")"
  echo "==> $relative ($mode)"
  (
    cd "$module_dir"
    case "$mode" in
      build) go build ./... ;;
      vet) go vet ./... ;;
      test) go test -count=1 ./... ;;
      race) go test -race -count=1 ./... ;;
      all) go build ./... && go vet ./... && go test -count=1 ./... && go test -race -count=1 ./... && go mod verify && go mod tidy -diff ;;
      *) echo "unknown verification mode: $mode" >&2; exit 2 ;;
    esac
  )
done
