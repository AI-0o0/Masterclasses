#!/bin/sh
set -eu
repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
format_output="$(find "$repo_root" -type f -name '*.go' -not -path '*/vendor/*' -print0 | xargs -0 -r gofmt -l)"
if [ -n "$format_output" ]; then
  printf 'Go files need gofmt:
%s
' "$format_output" >&2
  exit 1
fi
printf '%s
' 'All Go files are gofmt-clean'
