#!/usr/bin/env bash
# Install the pinned audit toolchain into the ignored .tools tree.
# Usage: scripts/bootstrap-tools.sh
# Exit codes: 0 success; 1 unsupported host, missing prerequisite, or install failure.
set -uo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
readonly ROOT
readonly TOOL_ROOT=$ROOT/.tools
readonly BIN_ROOT=$TOOL_ROOT/bin
readonly SHELLCHECK_VERSION=0.12.0
readonly SHFMT_VERSION=3.14.1
readonly BATS_VERSION=v1.14.0
readonly BATS_SUPPORT_VERSION=v0.3.0
readonly BATS_ASSERT_VERSION=v2.2.4
readonly BATS_COMMIT=eb7f42f8d608ac693d7a4b67474f6714ea68cfc5
readonly BATS_SUPPORT_COMMIT=24a72e14349690bcbf7c151b9d2d1cdd32d36eb1
readonly BATS_ASSERT_COMMIT=f1e9280eaae8f86cbe278a687e6ba755bc802c1a

fail() {
  printf 'bootstrap-tools: %s\n' "$1" >&2
  exit 1
}

case $(uname -s):$(uname -m) in
  Linux:x86_64) ;;
  *) fail 'automatic binary bootstrap is verified only on Linux x86_64; install ShellCheck and shfmt with your platform package manager, then install the pinned Bats libraries manually' ;;
esac

for prerequisite in curl git sha256sum tar; do
  command -v "$prerequisite" >/dev/null 2>&1 || fail "required command not found: $prerequisite"
done

mkdir -p -- "$BIN_ROOT" || fail 'cannot create .tools/bin'
work_dir=$(mktemp -d -- "$TOOL_ROOT/.bootstrap.XXXXXXXX") || fail 'cannot create private download directory'
cleanup() {
  if [[ -n ${work_dir:-} && $work_dir == "$TOOL_ROOT"/.bootstrap.* && -d $work_dir && ! -L $work_dir ]]; then
    rm -rf -- "$work_dir"
  fi
}
trap cleanup EXIT

ensure_binary() {
  local name=$1 expected=$2 output
  local destination=$BIN_ROOT/$name
  if [[ -x $destination ]]; then
    output=$("$destination" --version 2>&1) || return 1
    [[ $output == *"$expected"* ]] || {
      printf 'bootstrap-tools: %s has unexpected version; expected %s\n' "$destination" "$expected" >&2
      return 1
    }
    return 0
  fi
  return 2
}

install_shellcheck() {
  local archive=$work_dir/shellcheck.tar.gz
  local url=https://github.com/koalaman/shellcheck/releases/download/v0.12.0/shellcheck-v0.12.0.linux.x86_64.tar.gz
  curl --silent --show-error --fail --location --retry 3 --connect-timeout 15 --output "$archive" "$url" || return 1
  printf '%s  %s\n' 11b3672390576d2dc9d7172d52d51a90f917100b07e0f840a1a96bcc6bc9294e "$archive" | sha256sum --check --status - || return 1
  tar -xzf "$archive" -C "$work_dir" || return 1
  cp -- "$work_dir/shellcheck-v0.12.0/shellcheck" "$BIN_ROOT/shellcheck" || return 1
  chmod 0755 -- "$BIN_ROOT/shellcheck"
}

install_shfmt() {
  local binary=$work_dir/shfmt
  local url=https://github.com/mvdan/sh/releases/download/v3.14.1/shfmt_v3.14.1_linux_amd64
  curl --silent --show-error --fail --location --retry 3 --connect-timeout 15 --output "$binary" "$url" || return 1
  printf '%s  %s\n' 76e77641faa025814b77f153b29796b8e6fa2fca03e0c76a691608b86c7ea7bf "$binary" | sha256sum --check --status - || return 1
  cp -- "$binary" "$BIN_ROOT/shfmt" || return 1
  chmod 0755 -- "$BIN_ROOT/shfmt"
}

ensure_binary shellcheck "$SHELLCHECK_VERSION"
case $? in
  0) ;;
  2) install_shellcheck || fail 'ShellCheck download or checksum verification failed' ;;
  *) fail 'existing ShellCheck could not be verified' ;;
esac
ensure_binary shfmt "v$SHFMT_VERSION"
case $? in
  0) ;;
  2) install_shfmt || fail 'shfmt download or checksum verification failed' ;;
  *) fail 'existing shfmt could not be verified' ;;
esac

clone_tag() {
  local repository=$1 tag=$2 expected_commit=$3 destination=$4
  local clone_path=$work_dir/clone-$tag
  if [[ -e $destination ]]; then
    local installed_commit
    installed_commit=$(git -C "$destination" rev-parse HEAD 2>/dev/null) || return 1
    [[ $installed_commit == "$expected_commit" ]] || return 1
    return 0
  fi
  git init --quiet "$clone_path" || return 1
  git -C "$clone_path" fetch --quiet --depth 1 "$repository" "refs/tags/$tag" || return 1
  local tag_commit
  tag_commit=$(git -C "$clone_path" rev-parse "FETCH_HEAD^{commit}" 2>/dev/null) || return 1
  [[ $tag_commit == "$expected_commit" ]] || return 1
  git -C "$clone_path" checkout --quiet --detach "$expected_commit" || return 1
  mv -- "$clone_path" "$destination"
}

clone_tag https://github.com/bats-core/bats-core.git "$BATS_VERSION" "$BATS_COMMIT" "$TOOL_ROOT/bats-core" || fail 'Bats core install or commit verification failed'
clone_tag https://github.com/bats-core/bats-support.git "$BATS_SUPPORT_VERSION" "$BATS_SUPPORT_COMMIT" "$TOOL_ROOT/bats-support" || fail 'bats-support install or commit verification failed'
clone_tag https://github.com/bats-core/bats-assert.git "$BATS_ASSERT_VERSION" "$BATS_ASSERT_COMMIT" "$TOOL_ROOT/bats-assert" || fail 'bats-assert install or commit verification failed'

"$BIN_ROOT/shellcheck" --version | sed -n '2p'
"$BIN_ROOT/shfmt" --version
"$TOOL_ROOT/bats-core/bin/bats" --version
