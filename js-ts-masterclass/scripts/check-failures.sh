#!/usr/bin/env bash
set -euo pipefail
root_dir="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root_dir"
checked=0
temp_stdout="$(mktemp)"
temp_stderr="$(mktemp)"
trap 'rm -f "$temp_stdout" "$temp_stderr"' EXIT
while IFS= read -r -d '' fail_file; do
  expected_file="${fail_file%.fail.js}.expected-error.txt"
  if [[ ! -f "$expected_file" ]]; then
    echo "Missing expected-error file for $fail_file" >&2
    exit 1
  fi
  if node "$fail_file" >"$temp_stdout" 2>"$temp_stderr"; then
    echo "Expected failure did not occur: $fail_file" >&2
    exit 1
  fi
  expected_message="$(cat "$expected_file")"
  if ! grep -Fq "$expected_message" "$temp_stderr"; then
    echo "Expected error text not found for $fail_file" >&2
    cat "$temp_stderr" >&2
    exit 1
  fi
  checked=$((checked + 1))
done < <(find solutions -name '*.fail.js' -print0)
echo "Verified $checked intentional JavaScript failures."
