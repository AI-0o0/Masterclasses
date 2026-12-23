#!/usr/bin/env bash
# Description: Demonstrate user login-profile fallback order.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
set -uo pipefail

if (($# > 0)); then
  printf 'Usage: run.sh [--help]\n' >&2
  exit 2
fi

temporary_home=$(mktemp -d) || exit 1
trap 'rm -rf -- "$temporary_home"' EXIT
trace_file=$temporary_home/trace
export TRACE_FILE=$trace_file
cat >"$temporary_home/.bash_profile" <<'PROFILE'
printf 'profile-A\n' >"$TRACE_FILE"
PROFILE
cat >"$temporary_home/.bash_login" <<'PROFILE'
printf 'profile-B\n' >"$TRACE_FILE"
PROFILE
cat >"$temporary_home/.profile" <<'PROFILE'
printf 'profile-C\n' >"$TRACE_FILE"
PROFILE
HOME=$temporary_home bash --login -c ':'
cat -- "$trace_file"
rm -- "$temporary_home/.bash_profile"
HOME=$temporary_home bash --login -c ':'
cat -- "$trace_file"
