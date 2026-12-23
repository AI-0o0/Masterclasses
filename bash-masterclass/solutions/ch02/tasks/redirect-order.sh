#!/usr/bin/env bash
# Demonstrate distinct output and error destinations.
set -uo pipefail
output_dir=${1:?usage: redirect-order.sh OUTPUT_DIRECTORY}
[[ -d $output_dir ]] || {
  printf 'not a directory: %s\n' "$output_dir" >&2
  exit 1
}
{
  printf 'data\n'
  printf 'problem\n' >&2
} >"$output_dir/stdout.txt" 2>"$output_dir/stderr.txt"
printf 'out=%s err=%s\n' "$(<"$output_dir/stdout.txt")" "$(<"$output_dir/stderr.txt")"
