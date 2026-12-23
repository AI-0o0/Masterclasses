#!/usr/bin/env bash
# DESCRIPTION: Copy, rename, and remove a file within a guarded private temp directory.
# USAGE: bash run.sh
# EXIT CODES: 0 on success, 1 if a file operation fails.
# snippet: solutions/ch01/examples/safe-file-ops/run.sh
set -uo pipefail

_tmpdir=
cleanup() {
  case $_tmpdir in
    "${TMPDIR:-/tmp}"/bash-ch01.*)
      if [[ -d $_tmpdir ]]; then
        rm -rf -- "$_tmpdir"
      fi
      ;;
  esac
}

main() {
  local source_file copy_file moved_file
  _tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/bash-ch01.XXXXXX") || return 1
  trap cleanup EXIT

  source_file="$_tmpdir/release notes.txt"
  copy_file="$_tmpdir/copy.txt"
  moved_file="$_tmpdir/ready for review.txt"

  printf 'release candidate\n' >"$source_file" || return 1
  cp -- "$source_file" "$copy_file" || return 1
  mv -- "$copy_file" "$moved_file" || return 1
  printf 'copied and renamed a filename containing spaces\n'
  rm -- "$moved_file" || return 1
  printf 'removed only the selected file\n'
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
