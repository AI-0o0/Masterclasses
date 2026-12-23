#!/usr/bin/env bash
# snippet: solutions/ch02/examples/redirection-order/run.sh
set -uo pipefail

tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
{
  printf 'out\n'
  printf 'err\n' >&2
} >"$tmp_dir/first" 2>&1
{
  printf 'out\n'
  printf 'err\n' >&2
} 2>&1 >"$tmp_dir/second" 2>"$tmp_dir/second-stderr"
printf 'first='
cat -- "$tmp_dir/first"
printf 'second='
cat -- "$tmp_dir/second"
printf 'second-stderr='
cat -- "$tmp_dir/second-stderr"
