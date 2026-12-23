#!/usr/bin/env bash
# Run ShellCheck, shfmt, Bats, expected-output and snippet checks.
# Usage: scripts/verify.sh [root]. Exit 0 only when all checks pass.
set -uo pipefail
root_arg=${1:-}
if [[ -n $root_arg ]]; then ROOT=$root_arg; else ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd); fi
readonly ROOT
SHELLCHECK=${SHELLCHECK:-}
SHFMT=${SHFMT:-}
BATS=${BATS:-}
if [[ -z $SHELLCHECK ]]; then
  if [[ -x $ROOT/.tools/bin/shellcheck ]]; then SHELLCHECK=$ROOT/.tools/bin/shellcheck; else SHELLCHECK=$(command -v shellcheck || true); fi
fi
if [[ -z $SHFMT ]]; then
  if [[ -x $ROOT/.tools/bin/shfmt ]]; then SHFMT=$ROOT/.tools/bin/shfmt; else SHFMT=$(command -v shfmt || true); fi
fi
if [[ -z $BATS ]]; then
  if [[ -x $ROOT/.tools/bats-core/bin/bats ]]; then BATS=$ROOT/.tools/bats-core/bin/bats; else BATS=$(command -v bats || true); fi
fi
readonly SHELLCHECK SHFMT BATS
status=0
mapfile -d '' -t shell_files < <(find "$ROOT" -type f -name '*.sh' -not -path '*/.git/*' -not -path '*/.tools/*' -not -name '*.fail.sh' -print0 | sort -z)
if [[ -x $SHELLCHECK ]]; then
  if ((${#shell_files[@]} > 0)); then "$SHELLCHECK" "${shell_files[@]}" || status=1; fi
else
  printf 'BLOCKED: ShellCheck not found at %s\n' "$SHELLCHECK" >&2
  status=1
fi
if [[ -x $SHFMT ]]; then
  if ((${#shell_files[@]} > 0)); then
    for file in "${shell_files[@]}"; do "$SHFMT" -d -i 2 -ci -- "$file" || status=1; done
  fi
  while IFS= read -r -d '' file; do
    "$SHFMT" -d -ln bats -i 2 -ci -- "$file" || status=1
  done < <(find "$ROOT" -type f -name '*.bats' -not -path '*/.git/*' -not -path '*/.tools/*' -print0 | sort -z)
else
  printf 'BLOCKED: shfmt unavailable\n' >&2
  status=1
fi
if [[ -x $BATS ]]; then
  mapfile -d '' -t bats_files < <(find "$ROOT" -type f -name '*.bats' -not -path '*/.git/*' -not -path '*/.tools/*' -print0 | sort -z)
  if ((${#bats_files[@]} > 0)); then BATS_LIB_PATH="${BATS_LIB_PATH:-$ROOT/.tools}" "$BATS" "${bats_files[@]}" || status=1; fi
else
  printf 'BLOCKED: Bats not found at %s\n' "$BATS" >&2
  status=1
fi
"$ROOT/scripts/check-expected.sh" "$ROOT" || status=1
"$ROOT/scripts/check-snippets.sh" "$ROOT" || status=1
python3 "$ROOT/scripts/check-links.py" || status=1
printf 'verification status=%d\n' "$status"
exit "$status"
