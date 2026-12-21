#!/usr/bin/env bash
set -euo pipefail
root_dir="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root_dir"
for script_name in typecheck lint format:check test build; do
  echo "== npm workspace check: $script_name =="
  npm run "$script_name" --workspaces --if-present
done
bash scripts/check-expected.sh
bash scripts/check-snippets.sh
bash scripts/check-failures.sh
