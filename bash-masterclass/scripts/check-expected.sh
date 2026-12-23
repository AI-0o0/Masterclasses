#!/usr/bin/env bash
# Check every example runner against expected-output.txt.
# Usage: scripts/check-expected.sh [root]. Exit 0 when all examples match.
set -uo pipefail
readonly ROOT=${1:-$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)}
status=0
count=0
temporary_root=$(mktemp -d) || {
  printf 'cannot create temporary directory for expected-output checks\n' >&2
  exit 1
}
trap 'if [[ -n $temporary_root && -d $temporary_root && ! -L $temporary_root ]]; then rm -rf -- "$temporary_root"; fi' EXIT
scan_roots=("$ROOT/solutions")
if [[ -d $ROOT/capstone ]]; then scan_roots+=("$ROOT/capstone"); fi
while IFS= read -r -d '' runner; do
  dir=${runner%/*}
  expected=$dir/expected-output.txt
  expected_stderr=$dir/expected-stderr.txt
  expected_status=$dir/expected-status.txt
  if [[ ! -f $expected || ! -f $expected_stderr || ! -f $expected_status ]]; then
    printf 'MISSING expected output, stderr, or status: %s\n' "$runner" >&2
    status=1
    continue
  fi
  count=$((count + 1))
  actual=$temporary_root/stdout
  actual_stderr=$temporary_root/stderr
  actual_status=$temporary_root/status
  bash "$runner" >"$actual" 2>"$actual_stderr"
  runner_status=$?
  printf '%s\n' "$runner_status" >"$actual_status"
  if ! diff -u -- "$expected" "$actual"; then
    printf 'FAIL stdout: %s\n' "$runner" >&2
    status=1
  fi
  if ! diff -u -- "$expected_stderr" "$actual_stderr"; then
    printf 'FAIL stderr: %s\n' "$runner" >&2
    status=1
  fi
  if ! diff -u -- "$expected_status" "$actual_status"; then
    printf 'FAIL status: %s\n' "$runner" >&2
    status=1
  fi
  rm -f -- "$actual" "$actual_stderr" "$actual_status"
done < <(find "${scan_roots[@]}" -type f -name run.sh -not -path '*/bug-museum/*' -not -path '*/.git/*' -not -path '*/.tools/*' -print0 | sort -z)
printf 'checked %d example runners\n' "$count"
exit "$status"
