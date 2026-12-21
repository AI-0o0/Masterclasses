#!/usr/bin/env bash
set -euo pipefail
root_dir="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root_dir"
checked=0
temp_output="$(mktemp)"
trap 'rm -f "$temp_output"' EXIT
while IFS= read -r -d '' expected_file; do
  example_dir="$(dirname "$expected_file")"
  run_file=""
  for candidate in run.js run.mjs run.ts; do
    if [[ -f "$example_dir/$candidate" ]]; then
      run_file="$example_dir/$candidate"
      break
    fi
  done
  if [[ -z "$run_file" && -f "$example_dir/run.cjs" ]]; then
    run_file="$example_dir/run.cjs"
  fi
  if [[ -z "$run_file" ]]; then
    echo "Missing run.js, run.mjs, or run.ts beside $expected_file" >&2
    exit 1
  fi
  case "$run_file" in
    *.ts) npx --no-install tsx "$run_file" >"$temp_output" ;;
    *) node "$run_file" >"$temp_output" ;;
  esac
  if ! diff -u "$expected_file" "$temp_output"; then
    echo "Output mismatch for $run_file" >&2
    exit 1
  fi
  checked=$((checked + 1))
done < <(find solutions -path '*/examples/*/expected-output.txt' -print0)
echo "Verified $checked stored example outputs."
