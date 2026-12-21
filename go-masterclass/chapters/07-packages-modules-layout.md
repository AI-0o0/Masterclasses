# Chapter 07 — Packages, Modules and Project Layout

## Title and overview

A Go package is a unit of names, compilation, and API design. A module is a versioned collection of packages with a stable import path. Good boundaries make dependencies legible, keep internal details private, and let a command or service reuse domain logic without importing the whole application. This chapter builds those boundaries and explains module versions, workspaces, vendoring, and the standard cmd/internal layout.

## Learning objectives

After this chapter you can:

- Choose package boundaries around cohesive behavior rather than file size.
- Design exported APIs and use internal to restrict imports.
- Explain modules, module paths, semantic import versioning, and go.mod directives.
- Detect and remove import cycles by making dependencies point toward stable concepts.
- Use go.work for local multi-module development and vendor for controlled offline builds.
- Build a reusable package and a command that depends on it.

## Concepts

### 1. Packages, names, and API boundaries

A package is a directory of source files that share a package clause. Files in one directory normally belong to one package; tests may use the same package or the package name followed by _test. The package name should be short and describe the domain concept. Exported identifiers begin with an uppercase letter. Exporting a name is a promise to support callers, so start with a small public surface.

~~~go
package main

import "fmt"

type Shipment struct {
	Destination string
	weightGrams int64
}

func NewShipment(destination string, weightGrams int64) (Shipment, error) {
	if destination == "" || weightGrams <= 0 {
		return Shipment{}, fmt.Errorf("destination and positive weight are required")
	}
	return Shipment{Destination: destination, weightGrams: weightGrams}, nil
}

func (shipment Shipment) WeightGrams() int64 { return shipment.weightGrams }

func main() {
	shipment, err := NewShipment("Cairo", 850)
	if err != nil {
		panic(err)
	}
	fmt.Println(shipment.Destination, shipment.WeightGrams())
}
~~~

Expected output:

~~~text
Cairo 850
~~~

The private field protects the positive-weight invariant. Callers can read a value through a method, but cannot construct an invalid weight by assigning the field. A constructor is useful when validation is required; Go does not require constructors for every struct, and a meaningful zero value is often better.

> **Non-idiomatic:** Export every field and helper “just in case.”
>
> **Idiomatic:** Export only names callers need. Keep representation and invariant-maintaining operations private.

> **Why Go does it this way:** Package visibility is intentionally simple: exported names cross the package boundary, while unexported names remain implementation details.

> **Common mistakes:** Making one package per file; using generic package names such as common; exposing mutable fields that break invariants; using package init functions for hidden setup.

> **Idiomatic way:** Group files by cohesive behavior. Prefer explicit constructors only when they enforce an invariant or configure meaningful behavior.

#### Mid-chapter task 1 — Review a public API

**Description:** Review the starter API for a parcel rating library and reduce accidental public surface.

**Requirements:** Keep quote calculation and supported service types public. Make parsing helpers and the internal rate table private. Add a test from an external package that proves callers can use the intended API without access to private details.

**Example input/output:** Quoting 800 grams for the local service returns 425 cents; an unknown service returns an error.

**Hint:** Put external tests in package shipping_test and use only exported names.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch07/task01/README.md).

### 2. Modules, import paths, and versions

A module is the root directory containing go.mod. Its module path is the prefix used by imports. The go directive declares the language and module semantics baseline, so this course uses go 1.23. Dependencies are selected by module version and recorded in go.mod and go.sum. The sum file authenticates downloaded module content; it is not a lock file in the same sense as some package managers, because Go's module selection is a reproducible graph selection algorithm.

Semantic import versioning requires major versions 2 and higher to use a /v2-style suffix in the module path. This permits incompatible major versions to coexist in one build. A library should document compatibility and tag releases; consumers should upgrade intentionally and review changelogs and vulnerability notices.

~~~go
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("build information unavailable")
		return
	}
	fmt.Println("module:", info.Main.Path)
	fmt.Println("go version:", info.GoVersion)
}
~~~

Expected output when run as the main package of this module:

~~~text
module: example.com/masterclass/ch07/examples
go version: go1.23.12
~~~

The exact toolchain version depends on the one used to build the program. Inspect go.mod and go list -m all when diagnosing dependency selection. Do not edit go.sum by hand.

> **Tip:** Before adopting a dependency, inspect its go.mod go directive and official release policy. A library that requires Go 1.24 would violate this course's Go 1.23 floor.

> **Common mistakes:** Importing a repository URL that does not match its module path; using a v2 release without /v2; upgrading every dependency automatically without reading changes.

> **Idiomatic way:** Keep module paths stable, use explicit tagged versions for releases, and let go get and go mod tidy maintain module metadata.

#### Mid-chapter task 2 — Diagnose a module mismatch

**Description:** Repair a local package import that does not match its module declaration.

**Requirements:** Make the module path and package import agree. Run go mod tidy, inspect go list -m all, and explain why a v2 module path needs its major suffix. Keep the declared Go version at 1.23.

**Example input/output:** go list ./... completes without “no required module provides package” errors.

**Hint:** Compare the module line at the top of go.mod with the import string used by the caller.

**Difficulty:** Easy.

**Reference:** [Task 2 solution](../solutions/ch07/task02/README.md).

### 3. Project layout, internal, and dependency direction

Go does not prescribe a universal repository tree. A small library often needs only go.mod and package directories. Applications commonly use cmd for executable entry points and internal for code that should only be imported inside the module. The compiler enforces internal visibility based on import path. A pkg directory is a convention, not a special feature; use it only when it clarifies a genuinely reusable public package.

Keep the dependency direction from delivery mechanisms toward stable domain behavior. A CLI can call a shipping package. The shipping package should not import cmd. If two packages import each other, move shared types into a lower-level cohesive package or make one package own the abstraction. Avoid a large “types” or “util” package that becomes a dumping ground.

~~~go
package main

import "fmt"

type WeightGrams int64

type Service string

const (
	Local  Service = "local"
	Express Service = "express"
)

func quoteCents(weight WeightGrams, service Service) (int64, error) {
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be positive")
	}
	if service == Local {
		return 200 + int64(weight+99)/100*25, nil
	}
	if service == Express {
		return 500 + int64(weight+99)/100*40, nil
	}
	return 0, fmt.Errorf("unknown service %q", service)
}

func main() {
	price, err := quoteCents(WeightGrams(800), Local)
	if err != nil {
		panic(err)
	}
	fmt.Println(price)
}
~~~

Expected output:

~~~text
400
~~~

This compact example keeps calculation in one package and leaves input parsing and output to main. In the project, the same function belongs in a reusable shipping package and the CLI becomes an adapter. The command should not duplicate rate logic.

> **Go Proverb:** A little copying is better than a little dependency.

Use that proverb to resist adding a dependency for a few stable lines, not to duplicate complex business rules or security-sensitive code.

> **Common mistakes:** Importing a cmd package from a library; making every package depend on a broad app package; assuming internal is a privacy sandbox from reflection or unsafe code.

> **Idiomatic way:** Put domain rules in small packages. Make cmd packages thin. Use internal for module-private application wiring and adapters.

#### Mid-chapter task 3 — Break an import cycle

**Description:** Refactor a cycle between the parcel service and command package.

**Requirements:** Move quote rules into shipping. Keep argument parsing and printing in cmd/shipquote. Ensure shipping has no dependency on cmd, and add a shipping package test.

**Example input/output:** go list ./... shows both packages and go test ./... passes without an import cycle.

**Hint:** A package must not import its caller. Pass inputs into a function and return a result or error.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch07/task03/README.md).

### 4. Workspaces, vendoring, and maintenance

A go.work file lets several local modules be developed together without editing their module requirements to local paths. It is useful when a repository intentionally contains multiple modules. A workspace changes dependency resolution during local commands, so CI should test the intended module behavior and workspaces should not silently mask missing releases. go work sync updates module requirements based on workspace builds; review the resulting changes.

Vendoring copies selected dependency source beneath vendor and records the vendor mode in vendor/modules.txt. It can support restricted build environments and supply-chain review. It adds repository size and must be regenerated after dependency changes. Modern Go automatically uses vendor mode when the module declares a Go version of 1.14 or newer and vendor exists; use -mod=mod when you intentionally need normal module resolution.

~~~go
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("no build metadata")
		return
	}
	fmt.Println("module:", info.Main.Path)
	for _, dependency := range info.Deps {
		if dependency.Path == "example.com/rates" {
			fmt.Println("rates version:", dependency.Version)
		}
	}
}
~~~

Expected output for a build without that dependency:

~~~text
module: example.com/masterclass/dependency-report
~~~

Build metadata is useful for diagnostics but should not expose private module paths in a public endpoint. Dependency review also includes license policy, maintenance, transitive graph size, and vulnerability scanning.

> **Warning:** A local workspace can make an unpublished replacement appear to work. Verify release modules outside the workspace before tagging or publishing.

## Chapter project — Shipping quote library and CLI

### Overview and learning goals

Build a reusable parcel shipping quote package and a small CLI. This project reinforces package API design, module import paths, exported names, errors, tests, and the dependency direction from command to domain package.

### Functional requirements

1. Support local and express service types.
2. Accept weight in whole grams and reject non-positive values.
3. Calculate a deterministic price in integer cents using the rates documented by the starter README.
4. Return an error for unknown services and never print from the library.
5. Expose a CLI accepting service and weight flags and print one price line.
6. Keep the CLI dependent on the shipping package; the library must not import cmd.

### Non-functional requirements

- Keep all money values integer cents.
- Add unit tests for valid quotes, invalid weight, and unknown service.
- Use descriptive wrapped errors at the CLI boundary.
- Keep the public package API small and documented.

### File structure

~~~text
ch07-shipping/
├── go.mod
├── README.md
├── cmd/
│   └── shipquote/
│       └── main.go
└── shipping/
    ├── quote.go
    ├── quote_test.go
    └── quote_external_test.go
~~~

### File-by-file description

- go.mod declares example.com/masterclass/shipping and Go 1.23. It must not add dependencies for standard-library needs.
- README.md records rates, commands, API behavior, and acceptance examples. It must not contain implementation code that contradicts the package.
- cmd/shipquote/main.go parses flags, calls shipping.QuoteCents, formats errors, and owns process exit behavior. It must not duplicate pricing formulas.
- shipping/quote.go declares Service, Local, Express, QuoteCents, validation errors, and rate calculations. It must not read environment variables or print.
- shipping/quote_test.go tests package-level edge cases and rate boundaries. It must not rely on wall-clock time or network.
- shipping/quote_external_test.go tests the public API from package shipping_test. It must not access unexported implementation details.

### Step-by-step build guide

1. Define the module path and Service type with two supported constants.
2. Write QuoteCents(weightGrams int64, service Service) (int64, error) and validate inputs before arithmetic.
3. Use integer ceiling division to charge each started 100-gram unit. Local is 200 cents plus 25 cents per unit; express is 500 plus 40 cents per unit.
4. Add internal and external tests, including the 800-gram local quote.
5. Parse flags in cmd/shipquote and keep output formatting at the command boundary.
6. Run gofmt and the acceptance commands.

### Acceptance criteria

- go test ./... passes.
- go vet ./... passes.
- go run ./cmd/shipquote -service local -grams 800 prints quote_cents=400.
- A zero weight and unknown service produce a clear error and non-zero exit status.
- External package tests compile using only exported API.

### Stretch goals

- Add destination zones as a validated value type.
- Add a JSON output flag without changing the pricing package.
- Add a major-version v2 API in a separate module and explain the /v2 import path.

**Reference solution:** [Shipping quote reference](../solutions/ch07/project/README.md).

## Recap

- Packages group cohesive behavior and define visibility.
- Exported names form an API contract; keep the public surface small.
- go.mod defines a module path and a Go language baseline.
- Major versions 2+ use a major suffix in module paths.
- internal restricts imports to the parent tree; cmd is a convention for binaries.
- Prevent import cycles by directing dependencies toward stable behavior.
- Workspaces support local multi-module edits; vendoring supports controlled source availability.
- Keep the CLI thin and money in integer minor units.

## Self-check quiz

1. What makes an identifier exported?
2. What is the purpose of the module path in go.mod?
3. Why does a v2 module normally use /v2 in its import path?
4. What kind of imports does internal restrict?
5. Name one risk of relying on go.work during release verification.

<details>
<summary>Answers</summary>

1. Its name begins with an uppercase Unicode letter.
2. It is the import-path prefix for packages in the module and the module's identity in dependency resolution.
3. It allows incompatible major versions to coexist as distinct import paths.
4. Imports from packages outside the parent directory tree of the internal directory.
5. It can make unpublished local code resolve successfully even when the released module cannot be built.

</details>

## Further reading

- [Go Modules Reference](https://go.dev/ref/mod)
- [Organizing a Go module](https://go.dev/doc/modules/layout)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)
- [go command documentation](https://pkg.go.dev/cmd/go)
- [debug.ReadBuildInfo](https://pkg.go.dev/runtime/debug#ReadBuildInfo)

