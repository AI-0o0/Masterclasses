# Contributing

Use Bash 4.4 or newer for Bash examples and keep GNU/Linux behavior explicit where it matters.

Before submitting a change:

1. Run bash -n on changed shell scripts.
2. Run shfmt -d -i 2 -ci on changed shell scripts and Bats files.
3. Run ShellCheck on changed shell scripts.
4. Run make check from the repository root.
5. Capture deterministic expected output by running the real example; never invent a golden file.

Keep examples safe on filenames containing spaces, newlines, wildcard characters, and leading dashes. Put intentional failures in clearly named files and keep dangerous operations inside guarded temporary directories. Do not add credentials, machine-specific paths, or generated tool checkouts.
