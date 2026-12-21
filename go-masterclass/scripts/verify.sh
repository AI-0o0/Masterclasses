#!/bin/sh
set -eu
repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-buildvcs=false"
find "$repo_root" -type f -name go.mod -not -path '*/vendor/*' -print | sort | while IFS= read -r mod_file; do
  module_dir="$(dirname "$mod_file")"
  echo "==> $module_dir"
  (cd "$module_dir" && go build ./... && go vet ./... && go test ./... && go test -race ./... && go clean ./...)
done
