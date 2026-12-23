# Environment report reference solution

Run bash solutions/ch00/project/bin/environment-report from the repository root. It reports the Bash version, independent login and interactive flags, and availability of selected tools without installing packages or contacting the network.

Run its Bats tests with BATS_LIB_PATH="$PWD/.tools" .tools/bats-core/bin/bats solutions/ch00/project/tests/environment-report.bats.
