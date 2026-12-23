#!/usr/bin/env bats

bats_load_library 'bats-support'
bats_load_library 'bats-assert'
bats_require_minimum_version 1.5.0

setup() {
  project_root=$(cd -- "$BATS_TEST_DIRNAME/../../../.." && pwd)
  script=$project_root/solutions/ch00/project/bin/environment-report
}

@test 'help prints usage and succeeds' {
  run --separate-stderr "$script" --help
  assert_success
  assert_output 'Usage: environment-report [--help]'
  assert_stderr ''
}

@test 'report prints required keys and optional tools' {
  run --separate-stderr "$script"
  assert_success
  assert_output --partial 'bash_version='
  assert_output --partial 'interactive='
  assert_output --partial 'login_shell='
  assert_output --partial 'awk='
  assert_output --partial 'jq='
  assert_output --partial 'shellcheck='
  assert_output --partial 'shfmt='
  assert_output --partial 'bats='
  assert_stderr ''
}

@test 'unknown arguments return status 2 and usage on stderr' {
  run --separate-stderr "$script" --unknown
  assert_failure 2
  assert_output ''
  assert_stderr 'Usage: environment-report [--help]'
}

@test 'sourcing defines functions without output or shell option changes' {
  run --separate-stderr bash -c 'before=$-; source "$1"; [[ $before == "$-" ]]; printf sourced' _ "$script"
  assert_success
  assert_output 'sourced'
  assert_stderr ''
}
