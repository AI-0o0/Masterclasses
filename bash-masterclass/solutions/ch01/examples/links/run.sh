#!/usr/bin/env bash
# DESCRIPTION: Show hard-link identity and symbolic-link indirection without inode numbers.
# USAGE: bash run.sh
# EXIT CODES: 0 on success, 1 if link creation fails.
# snippet: solutions/ch01/examples/links/run.sh
set -uo pipefail

_tmpdir=
cleanup() {
  case $_tmpdir in
    "${TMPDIR:-/tmp}"/bash-ch01-links.*)
      if [[ -d $_tmpdir ]]; then
        rm -rf -- "$_tmpdir"
      fi
      ;;
  esac
}

main() {
  local original hard_link symbolic_link
  _tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/bash-ch01-links.XXXXXX") || return 1
  trap cleanup EXIT
  original="$_tmpdir/release.txt"
  hard_link="$_tmpdir/release-backup.txt"
  symbolic_link="$_tmpdir/current"

  printf 'release 7\n' >"$original" || return 1
  ln -- "$original" "$hard_link" || return 1
  ln -s -- 'release.txt' "$symbolic_link" || return 1
  if [[ $original -ef $hard_link ]]; then
    printf 'hard link refers to the same file identity\n'
  fi
  if [[ -L $symbolic_link && $symbolic_link -ef $original ]]; then
    printf 'symbolic link resolves to the target\n'
  fi
  printf 'all three paths currently read: '
  cat -- "$original" "$hard_link" "$symbolic_link" | tr '\n' ' '
  printf '\n'
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
