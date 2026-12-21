# 00 · Setup and Tooling

## Overview

This chapter establishes the runtime and workflow used throughout the course. JavaScript is the language defined by ECMAScript. Node.js provides a host runtime around V8 plus APIs for files, networking, processes, timers, and modules. Knowing that boundary helps explain why browser APIs and Node APIs differ.

## Learning objectives

After this chapter you can:

- Install and select the pinned Node version with a version manager.
- Explain the difference between ECMAScript, an engine, and a runtime.
- Use the Node REPL, run a file, and define npm scripts.
- Use watch mode, linting, formatting, tests, and the debugger.
- Find the right section of MDN or the ECMAScript specification for a question.

## Concept: language, engine, and runtime

ECMAScript specifies language behavior such as declarations, objects, promises, and modules. V8 is an engine that parses and executes JavaScript. Node embeds V8 and adds host facilities. A browser also embeds a JavaScript engine, then supplies browser objects such as document and fetch.

~~~text
┌────────────────────┐
│ ECMAScript language│  syntax and language semantics
└─────────┬──────────┘
          │ implemented by
┌─────────▼──────────┐
│ Engine: V8         │  parse, compile, execute, collect memory
└─────────┬──────────┘
          │ embedded in
┌─────────▼──────────┐
│ Runtime: Node.js   │  filesystem, sockets, process, timers
└────────────────────┘
~~~

Use the runtime probe below to distinguish the Node host from the language engine. The exact V8 build changes with Node patch releases, so print only the stable host name and global type.

<!-- source-file: solutions/ch00/examples/runtime/run.js -->
~~~js
console.log(process.release.name);
console.log(typeof fetch);
~~~

Expected output

~~~text
node
function
~~~

Why it works this way: ECMAScript does not specify process or the filesystem. Node creates process and installs fetch as a host global. Browsers use different host globals even when the same language syntax works in both.

> **Common misconception** JavaScript and Node.js are not synonyms. A JavaScript engine can run without Node's process or filesystem APIs.

> **Rule of Thumb** When an API is unfamiliar, first ask whether it belongs to ECMAScript, Node, or another host.

### Task: classify the API

Classify Promise, Array, process, setTimeout, document, and Buffer as language, Node host, browser host, or host-provided API shared by common runtimes. Give one reason for each. Sample result: Promise is an ECMAScript object, process is Node-specific, and document is browser-specific. Hint: check Node globals and MDN rather than guessing from syntax. Difficulty: Easy. Reference answer: [Chapter 00 task solutions](../../solutions/ch00/tasks/api-classification.md).

## Concept: install Node and use npm

Use a version manager so a project can state its expected runtime. This repository pins Node 26.15.1 in .nvmrc and package.json engines. Examples below use nvm syntax. On Windows, use a compatible Windows version manager and select the same version.

~~~bash
nvm install 26.15.1
nvm use
node --version
npm --version
~~~

The environment used to author this course had Node 26.14.0 and npm 12.2.3. The current course baseline is 26.15.1. npm is included with Node. pnpm and yarn are alternatives with different workspace and lockfile behavior. This course uses npm so learners practice the package manager shipped with Node.

The package manifest declares what a package is and how to run it. A lockfile records the resolved dependency graph so installs are repeatable. The CLI project in this chapter has no external dependencies, which makes its package and script behavior easy to inspect.

<!-- source-file: solutions/ch00/examples/package-mode/run.js -->
~~~js
console.log(import.meta.url.startsWith("file:") ? "ES module" : "unexpected module mode");
~~~

Expected output

~~~text
ES module
~~~

Why it works this way: the package's type field tells Node to interpret .js files as ESM. The import.meta object is available in ESM and describes the current module. CommonJS has different module variables and loading behavior, covered later.

> **Common mistake** Running npm install without checking the package directory can create a lockfile in the wrong place. Run commands from the directory containing the intended package.json.

> **Tip** Use npm run to list scripts when you join a repository with unfamiliar commands.

### Task: inspect a package

Open the chapter project package.json and describe name, type, engines, scripts, and dependencies. Then run its check script. Expected terminal result includes runtime=ok. Hint: npm scripts execute with the package's local binaries on PATH. Difficulty: Easy. Reference: [Chapter 00 project](../../solutions/ch00/project/README.md).

## Concept: run, watch, lint, format, and test

Node can run a JavaScript file directly. The --watch flag restarts it when the file changes. ESLint catches suspicious patterns and enforces project rules. Prettier formats source consistently. Tests record behavior that must remain true.

~~~bash
node src/cli.js --check
npm test
~~~

Expected output from the first command

~~~text
runtime=ok
~~~

The test runner prints a TAP summary with two passing tests. TAP includes durations, so the exact complete output is intentionally not copied. The assertions and exit code are deterministic.

Why it works this way: npm scripts are ordinary commands run in a package context. A nonzero process exit code indicates failure to automation. The script is therefore a useful interface for a person and continuous integration.

> **Rule of Thumb** A green formatter does not prove correctness. Use formatting, linting, type checking, and tests for their different jobs.

<!-- source-file: solutions/ch00/examples/basic-run/run.js -->
~~~js
const total = 19 + 23;
console.log(total);
~~~

Expected output

~~~text
42
~~~

This three-line program can be saved as a file and run with node file.js. For fast experiments, paste expressions into node to enter the REPL. Press Ctrl+D to exit on Unix-like systems.

### Task: watch a file

Create a file that prints started, run it with node --watch, change the printed word, and confirm Node restarts the process. Do not assert exact terminal formatting because Node's watch message may vary by patch. Hint: the program's own output is separate from the watch supervisor's notice. Difficulty: Easy. Reference implementation: [Chapter 00 examples](../../solutions/ch00/examples/).

## Concept: debugger and documentation

Run node --inspect-brk src/cli.js --check and attach Chrome DevTools or an editor debugger to inspect the paused process. Set a breakpoint before the runtime check, step through the branch, and inspect process.versions. Debuggers observe actual state and are more reliable than adding many temporary logs.

MDN is a practical reference. Read its compatibility information and examples, then use the specification when the exact algorithm matters. In the ECMAScript specification, search for the operation name, such as ToPrimitive or GetValue. Algorithms use abstract operations as named steps. Follow the operation called by the section you are reading rather than trying to read the whole specification linearly. Node's API documentation answers host-specific questions such as inspector and filesystem behavior.

> **Common misconception** The specification is not written as a beginner tutorial. It defines observable behavior precisely, often through algorithms and internal records.

> **Interview Question** Where would you look to determine whether process.nextTick is standardized? **Model answer** It is a Node API, so I would search the Node process documentation. ECMAScript specifies promises and jobs, but not Node's process object.

### Task: debugger observation

Set a breakpoint in src/cli.js and record the type and major version of process.versions.node. Expected values are a string and major 26. Hint: do not infer the type from the value's appearance. Difficulty: Medium. Reference: [Chapter 00 project](../../solutions/ch00/project/README.md).

## Chapter project: Toolcheck CLI

Build and run the reference project or implement it from this specification. The project checks the Node major version and offers a help mode.

### Goals and functional requirements

1. node src/cli.js --check prints runtime=ok and exits 0 on Node 26 or newer.
2. node src/cli.js --help prints one usage line and exits 0.
3. Unsupported runtime prints runtime=unsupported to stderr and exits 1.
4. Unknown options print an error and exit 2.

Non-functional requirements: use only built-in Node APIs, keep output deterministic, document the supported version, and test all CLI exit paths with node:test and child_process.

### File tree

~~~text
ch00-toolcheck/
├── package.json
├── README.md
├── src/
│   └── cli.js
└── test/
    └── cli.test.js
~~~

### File responsibilities

- package.json declares ESM, Node engine, and start/check/test scripts. It must not contain runtime dependencies.
- README.md documents install, usage, and expected commands. It must not duplicate implementation details.
- src/cli.js exports parseArgs(argv), supportsRuntime(version), and main(argv). It owns argument parsing and exit behavior. It must not start a server or read files.
- test/cli.test.js contains node:test cases for help, supported runtime, and invalid arguments. It must not depend on network or wall-clock time.

### Build milestones

1. Create the package manifest and validate its JSON.
2. Implement parseArgs(argv) with explicit result variants.
3. Implement main(argv) using process.versions and process output streams.
4. Spawn the CLI in tests and assert exit code/stdout/stderr.
5. Run npm test and npm run check from the project directory.

Acceptance: npm test exits 0 with two or more passing tests. npm run check prints runtime=ok and exits 0 under Node 26. Stretch goals: add --json output; add a --minimum-version option; add a test for malformed major version parsing through an injected runtime value.

Reference solution: [solutions/ch00/project](../../solutions/ch00/project/README.md).

## Recap

- ECMAScript defines the language; V8 executes JavaScript; Node supplies host APIs.
- Pin Node for reproducible work and check package engines.
- npm scripts give people and automation stable entry points.
- A lockfile records resolved dependencies.
- Lint, formatting, tests, and debugging answer different questions.
- Use MDN for practical guidance and the specification for exact language algorithms.

## Self-check quiz

1. What does V8 provide, and what does Node add?
2. Why does this course record Node in both .nvmrc and engines?
3. Which check proves that formatting is consistent?
4. Where should you investigate process.nextTick behavior?
5. Predict the output of the runtime probe near the beginning of the chapter.

<details>
<summary>Answers</summary>

1. V8 parses and runs JavaScript. Node embeds V8 and supplies host facilities such as process and filesystem APIs.
2. .nvmrc helps version managers select a runtime. engines declares package compatibility to tooling.
3. Prettier check. It says nothing by itself about runtime correctness.
4. Node's process documentation because process.nextTick is a Node host API.
5. node and function. Node names its release process as node and provides fetch as a function.
</details>

## Further reading

- [MDN JavaScript Guide](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide)
- [ECMAScript specification](https://tc39.es/ecma262/) — use search for a named operation and follow its calls.
- [javascript.info](https://javascript.info/)
- [Node.js CLI documentation](https://nodejs.org/api/cli.html)
- [npm documentation](https://docs.npmjs.com/)
- [ESLint getting started](https://eslint.org/docs/latest/use/getting-started)
- [Prettier documentation](https://prettier.io/docs/)
- [Node.js test runner](https://nodejs.org/api/test.html)
