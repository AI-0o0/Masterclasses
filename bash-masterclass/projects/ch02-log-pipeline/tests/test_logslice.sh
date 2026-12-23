#!/usr/bin/env bash
# Minimal black-box tests for logslice.sh.
set -euo pipefail
root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
script=$root_dir/bin/logslice.sh
fixture=$root_dir/fixtures/access.log
output=$("$script" "$fixture")
expected=$'endpoint count\n/api 3\n/health 2'
[[ $output == "$expected" ]]
level_output=$("$script" --level ERROR "$fixture")
[[ $level_output == $'endpoint count\n/api 1' ]]
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
cp -- "$fixture" "$tmp_dir/-audit log.log"
(
  cd -- "$tmp_dir"
  path_output=$("$script" -- '-audit log.log')
  [[ $path_output == "$expected" ]]
)
if "$script" --unknown "$fixture" >"$tmp_dir/stdout" 2>"$tmp_dir/stderr"; then
  printf 'expected unknown-option status 2\n' >&2
  exit 1
else
  status=$?
fi
[[ $status -eq 2 ]]
[[ ! -s $tmp_dir/stdout ]]
[[ -s $tmp_dir/stderr ]]
printf 'logslice tests: PASS\n'
