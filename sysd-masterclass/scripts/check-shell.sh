#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
SCRIPTS=(
  "$ROOT/scripts/check-diagrams.sh"
  "$ROOT/scripts/check-links.sh"
  "$ROOT/scripts/check-structure.sh"
  "$ROOT/scripts/check-shell.sh"
  "$ROOT/scripts/verify.sh"
)

if command -v shellcheck >/dev/null 2>&1; then
  shellcheck "${SCRIPTS[@]}"
  exit 0
fi

if ! command -v docker >/dev/null 2>&1; then
  echo 'Install ShellCheck or Docker to run the shell lint check.' >&2
  exit 2
fi

docker_config=$(mktemp -d)
trap 'rm -rf "$docker_config"' EXIT
printf '{"auths":{}}\n' > "$docker_config/config.json"
docker --config "$docker_config" run --rm \
  -v "$ROOT:/course:ro" \
  koalaman/shellcheck@sha256:58f379f5dc85dd049c9795f66706745f7cf9c8638f5149f4a5b87c0d42de4149 \
  /course/scripts/check-diagrams.sh \
  /course/scripts/check-links.sh \
  /course/scripts/check-structure.sh \
  /course/scripts/check-shell.sh \
  /course/scripts/verify.sh
