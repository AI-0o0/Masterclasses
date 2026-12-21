# Chapter 00 — Setup and Tooling

## Title and overview

Before learning syntax, learn how Go source becomes a program and how its toolchain expects projects to be arranged. This chapter installs the tools, distinguishes the historical GOPATH workspace from modern modules, and builds a repeatable edit/format/test workflow. Those habits matter in production because code must build reproducibly on another machine and in CI.

The course minimum is Go 1.23. The authoring machine has a newer toolchain; each module must declare Go 1.23 unless a dependency's own go directive requires a documented increase. Examples use only Go 1.23 features.

## Learning objectives

After this chapter you can:

- Install and inspect Go and distinguish toolchain version from project language version.
- Explain what GOPATH still controls and why new projects use modules.
- Create a module and import a package from the same module.
- Use run, build, test, fmt, vet, doc, and environment-inspection commands.
- Configure editor tools, goimports, and golangci-lint without treating them as substitutes for understanding code.
- Find and evaluate official language and package documentation.

## Concepts

### 1. Install Go and inspect the environment

Install a supported release from the official downloads page. Open a new terminal and check which executable the shell finds. The go command is compiler driver and project tool: it resolves modules, compiles packages, runs tests, and invokes tools. On a managed machine, follow platform installation instructions and ensure the intended go binary is on PATH.

~~~bash
go version
go env GOVERSION GOOS GOARCH GOPATH GOMOD
~~~

Example output (values vary by machine and directory):

~~~text
go version go1.23.0 linux/amd64
go1.23.0
linux
amd64
/home/learner/go
/home/learner/course/hello/go.mod
~~~

The first command reports the toolchain. GOVERSION, GOOS, and GOARCH identify release, target OS, and architecture. GOPATH commonly locates installed developer tools and downloaded module data. GOMOD identifies the selected module file; outside a module it may be empty or show /dev/null depending on toolchain and environment. PATH determines which executable runs. If the shell says command not found, investigate PATH before changing code.

Save this complete program as main.go in a module declaring Go 1.23, then run go run .

~~~go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Go:", runtime.Version())
	fmt.Println("OS:", runtime.GOOS)
	fmt.Println("Architecture:", runtime.GOARCH)
}
~~~

Example output:

~~~text
Go: go1.23.0
OS: linux
Architecture: amd64
~~~

Exact values depend on machine and compiler. Runtime values keep the program accurate on other operating systems and architectures.

> **Common mistakes:** Installing a second Go release but invoking the old one because it appears earlier on PATH; expecting GOMOD to name a file outside a module.

> **Idiomatic way:** Check go version and go env when build behavior differs between machines. Record the minimum project version and inspect the actual toolchain in CI.

> **Why Go does it this way:** Toolchain and target facts are exposed through standard commands and runtime values so one source tree can build for multiple targets without compiler-specific project files.

#### Mid-chapter task 1 — Inventory your toolchain

**Description:** Record the actual toolchain and environment used for this course.

**Requirements:** Run the commands above from an empty directory and inside a module. Record version, OS, architecture, GOPATH, and GOMOD. Explain GOPATH versus GOMOD in two sentences.

**Example input/output:** The version command might report Go 1.23.0 on Linux/amd64. GOMOD is empty outside a module and points to go.mod inside one.

**Hint:** An empty environment value can be a successful result; distinguish absence from command failure.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch00/task01/README.md).

### 2. GOPATH, modules, and package imports

GOPATH is the historical workspace model. Before modules, source was expected under GOPATH/src and import paths reflected workspace location. Modules are now the normal way to identify and version Go projects, so source can live anywhere. A go.mod file names a module and declares its Go language version and dependencies.

GOPATH still matters: it commonly identifies where go install puts executable tools and where module downloads are cached. It is not a requirement to put application source under GOPATH/src, and it should not be set to each project directory. A repository normally has one go.mod at its root; subdirectories become packages in that module.

Create these files and run go run . from greeting-demo. The two Go files form one runnable program.

~~~text
greeting-demo/
├── go.mod
├── main.go
└── greeting/greeting.go
~~~

go.mod contents:

~~~go.mod
module example.com/course/greeting-demo

go 1.23
~~~

~~~go
package greeting

// Message returns a greeting for a named person.
func Message(name string) string {
	return "Hello, " + name + "!"
}
~~~

~~~go
package main

import (
	"fmt"

	"example.com/course/greeting-demo/greeting"
)

func main() {
	fmt.Println(greeting.Message("Amina"))
}
~~~

Expected output:

~~~text
Hello, Amina!
~~~

The import path starts with module path and continues with package directory. The directory greeting contains package greeting, so callers write greeting.Message. An uppercase initial exports a name; a lowercase helper stays private. Package names should be short nouns and should not repeat their parent path without need.

> **Common mistakes:** Using relative imports such as ../greeting; putting multiple package clauses in one directory; changing a module path without updating imports.

> **Idiomatic way:** Create cohesive directories and import by module path. Use a stable repository-based module path for published modules.

> **Why Go does it this way:** Explicit module paths make dependency identity independent of checkout location and provide stable namespaces for versioned modules.

#### Mid-chapter task 2 — Add a package to a module

**Description:** Make a two-package module that converts temperatures.

**Requirements:** Put conversion logic in package temperature and the executable in package main. Export a Celsius-to-Fahrenheit function. Accept one number and reject missing or malformed input.

**Example input/output:** Running with 20 prints 20 C = 68 F. Running without an argument prints usage to stderr and exits nonzero.

**Hint:** Module path plus directory determines import path. Use strconv.ParseFloat for input parsing.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch00/task02/README.md).

### 3. The daily tool loop and your first test

The Go commands share package-loading rules. go run compiles and executes; go build compiles without running; go test compiles and runs tests; go fmt asks gofmt to format package files; go vet checks suspicious constructs using static analysis. Run from module root so ./... means all packages below it.

gofmt is the canonical formatter and ships with Go. Configure format-on-save or run gofmt before review. goimports, from golang.org/x/tools, combines formatting with import organization. It may add imports based on names, so review its changes. Pin a compatible version rather than blindly installing latest in reproducible builds.

A first test can be a small function check. Create the module and source below, then run go test ./..., go vet ./..., and go build ./....

~~~text
check-demo/
├── go.mod
├── main.go
└── main_test.go
~~~

go.mod contents:

~~~go.mod
module example.com/course/check-demo

go 1.23
~~~

~~~go
package main

func double(value int) int {
	return value * 2
}

func main() {}
~~~

~~~go
package main

import "testing"

func TestDouble(t *testing.T) {
	if got := double(21); got != 42 {
		t.Fatalf("double(21) = %d, want 42", got)
	}
}
~~~

Expected test output is similar to:

~~~text
ok  example.com/course/check-demo  0.002s
~~~

go test may cache results; use go test -count=1 ./... when checking a suspicious cached test. go vet is not proof of correctness. A passing build proves compilation, not behavior. A passing test proves only behavior exercised by that test.

> **Common mistakes:** Treating go build as a test; assuming clean vet means correct; testing implementation details instead of behavior.

> **Idiomatic way:** Run format, tests, vet, and build in CI. Test outcomes and failure cases. Add race testing once code uses concurrency.

> **Why Go does it this way:** The standard toolchain gives teams a consistent workflow across editors and platforms, making build and review behavior reproducible.

#### Mid-chapter task 3 — Diagnose a compiler message

**Description:** Repair a deliberate compile error and explain its diagnostic.

**Requirements:** In a temporary module, declare a local variable and never use it. Run go test ./... or go build ./..., record the diagnostic, fix the code, and rerun.

**Example input/output:** Broken source fails with a message similar to “declared and not used: label.” After using or removing the variable, tests pass.

**Hint:** Unused local variables are compile errors; unused package-level declarations are allowed.

**Difficulty:** Easy.

**Reference:** [Task 3 solution](../solutions/ch00/task03/README.md).

### 4. Editors, linters, and documentation

Use an editor with the official Go language server, gopls. Configure format-on-save and diagnostics, but avoid several tools rewriting the same file with conflicting settings. VS Code's Go extension and GoLand are common; Neovim and other editors can use gopls directly. The language server provides completion, navigation, rename, and diagnostics. It improves feedback but does not change Go semantics.

golangci-lint runs a configured group of linters. It is a third-party tool, not part of Go. Check in configuration and pin the CI version so local and CI findings agree. Start with useful checks, understand findings, and add stricter rules gradually. Do not silence findings wholesale just to get a green check. Use the official installation page for supported methods and versions.

Use go doc package.Symbol for local docs. Use pkg.go.dev to inspect APIs, source links, versions, and examples. Prefer official documentation for language and standard-library semantics. For dependencies, inspect docs for the selected version and its go directive; search results can describe newer APIs than your project supports.

~~~bash
go doc fmt.Println
go doc net/http.Server
~~~

The first command begins with output similar to:

~~~text
func Println(a ...any) (n int, err error)
    Println formats using the default formats for its operands and writes to standard output.
~~~

> **Tip:** Read the package overview before copying a call. Learn ownership, concurrency safety, and error behavior.

> **Warning:** Installing a linter at latest can change compatibility and findings. Pin versions in repeatable team workflows.

## Chapter Project — Toolcheck environment report

### Overview and learning goals

Build a command that reports toolchain and host environment. It reinforces module creation, package functions, imports, arguments, error exits, formatting, tests, and documentation lookup.

### Functional requirements

1. Accept exactly one non-empty label argument.
2. Print label, current time in RFC3339, runtime OS, and runtime Go version, one labeled field per line.
3. For missing, extra, or whitespace-only input, write a usage/error message to stderr and exit nonzero.
4. Keep report construction separate from process exit and terminal I/O so it is testable.
5. Supply the timestamp to a pure formatter to make output deterministic in tests.

Example invocation (timestamp varies):

~~~bash
go run . workstation
~~~

~~~text
label: workstation
time: 2026-02-03T10:20:30Z
os: linux
go: go1.23.0
~~~

### Non-functional requirements

- Use only the standard library and declare Go 1.23.
- Use errors for expected invalid input; do not panic.
- Tests must not depend on wall-clock time or host OS/version.
- Pass gofmt, go test ./..., go vet ./..., and go build ./....

### File structure

~~~text
ch00-toolcheck/
├── go.mod
├── main.go
├── report.go
├── report_test.go
└── README.md
~~~

### File-by-file description

- go.mod: declares module path and Go 1.23 language version; adds no dependencies.
- main.go: validates CLI arity, obtains runtime values and current time, calls report construction, writes success/error output, and chooses exit status. It contains no report-format rules or test-only hooks.
- report.go: defines report data, validates labels, and formats caller-supplied values. It reads no process arguments, environment, or wall clock.
- report_test.go: tests valid formatting and invalid labels with fixed time and host values; it calls no external service.
- README.md: explains build, run, sample output, and checks; it states which values vary by host.

### Step-by-step build guide

1. Initialize your module and set its language version to Go 1.23.
2. Define a report value and a signature such as NewReport(label, goos, version string, at time.Time) (Report, error).
3. Decide whether whitespace-only labels are invalid; trim for validation and consistently preserve or normalize display text.
4. Make formatting pure, with no hidden environment inputs.
5. Keep argument parsing in main and pass runtime.GOOS, runtime.Version(), and time.Now() into report construction.
6. Test output with a fixed UTC instant; table-test empty and whitespace-only labels.
7. Run format, test, vet, and build checks, then invoke the documented command manually.

### Acceptance criteria

- go test ./... passes; go vet ./... passes; go build ./... passes.
- go run . workstation prints exactly four labeled fields.
- Running with no label exits nonzero and prints usage to stderr.
- Unit tests use a fixed instant and do not depend on local OS/version.

### Stretch goals

1. Add JSON output with stable field names.
2. Add an RFC3339 timestamp override while keeping tests independent from wall time.
3. Include GOARCH and a build identifier supplied through ldflags.

**Reference solution:** [Toolcheck project solution](../solutions/ch00/project/README.md). Its project files match this tree.

## Recap

- Modules let source live outside GOPATH/src; GOPATH still commonly locates tools and caches.
- A module path plus directory path determines package import paths.
- gofmt is canonical; goimports is optional import-aware formatting.
- run, build, test, vet, and docs serve different purposes.
- go.mod declares module identity and language version; go.sum records dependency checksums.
- Pin third-party tool versions in repeatable workflows.
- Editor support improves feedback but does not replace reading diagnostics or tests.

## Self-check quiz

1. Must a modern Go project live under GOPATH/src?
2. What determines an import path inside a module?
3. What does go vet establish, and what does it not establish?
4. Why should report formatting receive time and runtime values as arguments?
5. Why pin golangci-lint in CI?

<details>
<summary>Answers</summary>

1. No. Modules permit source anywhere; GOPATH still commonly locates tools and caches.
2. The module path in go.mod plus the package's relative directory path.
3. Vet checks known suspicious constructs; it does not prove correctness or replace tests.
4. Explicit inputs make formatting deterministic and testable without host-state or wall-clock dependencies.
5. Tool versions can change compatibility and findings; pinning keeps checks reproducible.

</details>

## Further reading

- [Installing Go](https://go.dev/doc/install)
- [Getting started](https://go.dev/doc/tutorial/getting-started)
- [Managing dependencies](https://go.dev/doc/modules/managing-dependencies)
- [Go command documentation](https://go.dev/cmd/go/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Blog](https://go.dev/blog/)
- [Go Proverbs](https://go-proverbs.github.io/)
- [gopls](https://go.dev/gopls/)
- [goimports package](https://pkg.go.dev/golang.org/x/tools/cmd/goimports)
- [golangci-lint installation](https://golangci-lint.run/welcome/install/)
- Standard packages: [fmt](https://pkg.go.dev/fmt), [runtime](https://pkg.go.dev/runtime), [testing](https://pkg.go.dev/testing), [time](https://pkg.go.dev/time)
