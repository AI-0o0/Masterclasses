#!/usr/bin/env bash
# Check marked bash/sh fences exactly match canonical solution files.
# Usage: scripts/check-snippets.sh [root]. Exit 0 when all marked fences match.
set -uo pipefail
root_arg=${1:-}
if [[ -n $root_arg ]]; then ROOT=$root_arg; else ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd); fi
readonly ROOT
status=0
count=0
while IFS= read -r -d '' chapter; do
  temporary=$(mktemp)
  in_block=0
  target=''
  while IFS= read -r line || [[ -n $line ]]; do
    if ((in_block == 0)) && [[ $line == '```bash' || $line == '```sh' ]]; then
      : >"$temporary"
      in_block=1
      target=''
      continue
    fi
    if ((in_block == 1)) && [[ $line == '```' ]]; then
      in_block=0
      if [[ -n $target ]]; then
        if [[ ! -f $ROOT/$target ]]; then
          printf 'MISSING snippet: %s (%s)\n' "$target" "$chapter" >&2
          status=1
        elif ! cmp -s -- "$temporary" "$ROOT/$target"; then
          printf 'MISMATCH snippet: %s (%s)\n' "$target" "$chapter" >&2
          status=1
        else
          count=$((count + 1))
        fi
      fi
      continue
    fi
    if ((in_block == 1)); then
      printf '%s\n' "$line" >>"$temporary"
      if [[ $line == '# snippet: '* ]]; then
        target=${line#'# snippet: '}
      fi
    fi
  done <"$chapter"
  rm -f -- "$temporary"
done < <(find "$ROOT/chapters" -type f -name '*.md' -print0 2>/dev/null | sort -z)
printf 'checked %d marked snippets\n' "$count"
exit "$status"
