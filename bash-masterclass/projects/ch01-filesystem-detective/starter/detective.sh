#!/usr/bin/env bash
# DESCRIPTION: List files and symbolic links beneath a chosen root safely.
# USAGE: detective.sh --root DIRECTORY [--help]
# EXIT CODES: 0 report/help; 1 invalid root or scan failure; 2 usage error.
set -uo pipefail

usage() {
  printf 'Usage: detective.sh --root DIRECTORY [--help]\n'
}

die() {
  local status=$1
  shift
  printf 'detective: %s\n' "$*" >&2
  return "$status"
}

main() {
  local input_root root path relative_path kind size
  input_root=

  while (($# > 0)); do
    case $1 in
      --root)
        if (($# < 2)); then
          usage >&2
          die 2 'missing value for --root'
          return $?
        fi
        input_root=$2
        shift 2
        ;;
      --help)
        usage
        return 0
        ;;
      --)
        shift
        if (($# > 0)); then
          usage >&2
          die 2 'unexpected operands'
          return $?
        fi
        ;;
      *)
        usage >&2
        die 2 "unknown option: $1"
        return $?
        ;;
    esac
  done

  if [[ -z $input_root ]]; then
    usage >&2
    die 2 'provide --root DIRECTORY'
    return $?
  fi
  if [[ ! -d $input_root ]]; then
    die 1 'root is not a directory'
    return $?
  fi
  root=$(cd -- "$input_root" && pwd -P) || {
    die 1 'cannot resolve root directory'
    return $?
  }

  export LC_ALL=C
  printf 'PATH\tTYPE\tBYTES\n'
  while IFS= read -r -d '' path; do
    if [[ -d $path && ! -L $path ]]; then
      continue
    fi
    relative_path=$(realpath --relative-to "$root" -- "$path") || return 1
    if [[ -L $path ]]; then
      kind=symlink
    else
      kind='file'
    fi
    size=$(stat -c '%s' -- "$path") || {
      die 1 'cannot inspect a file during the scan'
      return $?
    }
    printf '%q\t%s\t%s\n' "$relative_path" "$kind" "$size"
  done < <(find "$root" -mindepth 1 -print0 | sort -z)
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
