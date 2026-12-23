#!/usr/bin/env bash
set -uo pipefail
file=${1:?usage: fd-report.sh FILE}
exec 3>>"$file"
printf 'stdout-line\n'
printf 'audit-line\n' >&3
exec 3>&-
printf 'audit-bytes=%s\n' "$(wc -c <"$file")"
