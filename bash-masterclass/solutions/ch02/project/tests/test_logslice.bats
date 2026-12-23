#!/usr/bin/env bats

bats_load_library 'bats-support'
bats_load_library 'bats-assert'
bats_require_minimum_version 1.5.0

setup() {
  project_dir=$(cd -- "${BATS_TEST_DIRNAME}/.." && pwd)
  script=$project_dir/bin/logslice.sh
  fixture=$project_dir/fixtures/access.log
  temp_dir=''
}

teardown() {
  if [[ -n $temp_dir ]]; then
    rm -rf -- "$temp_dir"
  fi
}

@test 'help prints usage and succeeds' {
  run --separate-stderr "$script" --help
  assert_success
  assert_output --partial 'Usage: logslice.sh'
  assert_stderr ''
}

@test 'default counts are sorted and deterministic' {
  run --separate-stderr "$script" "$fixture"
  assert_success
  assert_output $'endpoint count\n/api 3\n/health 2'
  assert_stderr ''
}

@test 'level filter selects matching rows' {
  run --separate-stderr "$script" --level ERROR "$fixture"
  assert_success
  assert_output $'endpoint count\n/api 1'
  assert_stderr ''
}

@test 'double dash and a leading-dash filename with spaces work' {
  temp_dir=$(mktemp -d)
  cp -- "$fixture" "$temp_dir/-audit log.log"
  run --separate-stderr bash -c 'cd -- "$1" && exec "$2" -- "-audit log.log"' _ "$temp_dir" "$script"
  assert_success
  assert_output $'endpoint count\n/api 3\n/health 2'
  assert_stderr ''
}

@test 'unknown options return status 2 and print usage on stderr' {
  run --separate-stderr "$script" --unknown "$fixture"
  assert_failure 2
  assert_output ''
  assert_stderr --partial 'Usage: logslice.sh'
}

@test 'missing files return status 1 with a diagnostic' {
  run --separate-stderr "$script" /no/such/log-file
  assert_failure 1
  assert_output ''
  assert_stderr --partial 'cannot read input'
}

@test 'missing option values return status 2' {
  run --separate-stderr "$script" --level
  assert_failure 2
  assert_output ''
  assert_stderr --partial 'Usage: logslice.sh'
}

@test 'sourcing defines functions without running the command' {
  run --separate-stderr bash -c 'before=$-; source "$1"; [[ $before == "$-" ]]; printf sourced' _ "$script"
  assert_success
  assert_output 'sourced'
  assert_stderr ''
}
