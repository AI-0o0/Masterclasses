#!/bin/sh
set -eu
repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
export GOFLAGS=-buildvcs=false
find "$repo_root" -type f -name go.mod -not -path '*/vendor/*' -print | sort | while IFS= read -r mod_file; do
  module_dir="$(dirname "$mod_file")"
  relative="$(printf '%s' "$module_dir" | sed "s|^$repo_root/||")"
  printf '==> %s
' "$relative"
  (cd "$module_dir" && go vet ./...)
done
command -v actionlint >/dev/null 2>&1 || { echo 'actionlint is required; run make install-tools' >&2; exit 1; }
find "$repo_root" -type f -path '*/.github/workflows/*.yml' -print0 | xargs -0 -r actionlint
