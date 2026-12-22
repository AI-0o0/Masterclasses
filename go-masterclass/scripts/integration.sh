#!/bin/sh
set -eu
repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
if ! docker info >/dev/null 2>&1; then
  echo 'Docker is required for the integration gate; see VERIFY_LOCALLY.md for the native PostgreSQL alternative.' >&2
  exit 1
fi
run_testcontainers() {
  module_dir="$1"
  relative="$(printf '%s' "$module_dir" | sed "s|^$repo_root/||")"
  printf '==> %s
' "$relative"
  (cd "$module_dir" && RUN_TESTCONTAINERS=1 go test -count=1 ./...)
}
run_testcontainers "$repo_root/solutions/ch11/examples"
run_testcontainers "$repo_root/solutions/ch14/examples"
run_testcontainers "$repo_root/solutions/ch14/project"
run_testcontainers "$repo_root/solutions/ch15/project"
printf '%s
' '==> capstone/ledgerly (integration tag)'
(cd "$repo_root/capstone/ledgerly" && go test -count=1 -tags=integration ./tests/integration)
