#!/usr/bin/env bash
# Black-box checks for the four chapter task reference solutions.
set -uo pipefail
root_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
output=$("$root_dir/tasks/fd-report.sh" "$tmp_dir/audit.log")
[[ $output == $'stdout-line\naudit-bytes=11' ]]
[[ $(<"$tmp_dir/audit.log") == audit-line ]]
output=$("$root_dir/tasks/redirect-order.sh" "$tmp_dir")
[[ $output == 'out=data err=problem' ]]
output=$("$root_dir/tasks/heredoc-filter.sh")
[[ $output == $'/api\n/login\nsaved=2' ]]
output=$("$root_dir/tasks/pipeline-status.sh")
[[ $output == 'pipeline=1 left=1 right=0' ]]
printf 'chapter 02 task tests: PASS (4 tasks)\n'
