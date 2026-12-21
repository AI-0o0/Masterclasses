# 06 · Modules and Packages

## Overview

Modules define boundaries for code and state. ESM is the standard module system used in this course. CommonJS remains important in existing Node packages. Their loading models differ, especially around evaluation, caching, bindings, and circular dependencies. Package metadata decides how Node resolves files, and lockfiles record dependency resolution.

## Learning objectives

- Explain ESM imports, exports, live bindings, evaluation order, and top-level await.
- Compare ESM with CommonJS require and its cache.
- Predict how circular dependencies can expose partially initialized state.
- Use package exports/imports and understand Node's package resolution role.
- Use semver ranges, lockfiles, workspaces, and npm audit carefully.

## ESM live bindings and evaluation

ESM declarations are linked before evaluation. Imports are read-only live bindings to exports. If the exporting module updates an exported binding, importers observe the current value. The dependency graph is evaluated in dependency order. Static imports are not ordinary statements that run only when execution reaches their textual line. Top-level await can suspend module evaluation and delay importers.

~~~text
entry.mjs imports service.mjs
       │ link graph and connect import binding
       ▼
evaluate dependencies before importer
       │
       ├── export binding changes later ──► importer sees current binding
       └── top-level await ───────────────► dependent evaluation waits
~~~

### Predict the output 1

<!-- source-file: solutions/ch06/examples/live-experiment/run.js -->
~~~js
import { status, markReady } from "./state.js";
console.log(status);
markReady();
console.log(status);
~~~

<details><summary>Answer and reasoning</summary>

Output is pending then ready. status is an imported live binding. markReady updates the exported binding in its owning module, and the importer reads the updated value.
</details>

### Predict the output 2

<!-- source-file: solutions/ch06/examples/evaluation-order/run.js -->
~~~js
import "./dependency.js";
console.log("entry");
~~~

<details><summary>Answer and reasoning</summary>

Output is dependency then entry. The dependency is evaluated before the importer body. Static imports participate in graph linking and evaluation rather than acting as a runtime call at their textual position.
</details>

### Predict the output 3

<!-- source-file: solutions/ch06/examples/top-level-await/run.js -->
~~~js
console.log("before");
await Promise.resolve();
console.log("after");
~~~

<details><summary>Answer and reasoning</summary>

Output is before then after. Top-level await suspends the module continuation until the awaited promise fulfills. Importers wait for the module evaluation to complete.
</details>

<!-- source-file: solutions/ch06/examples/live-experiment/run.js -->
~~~js
import { status, markReady } from "./state.js";
console.log(status);
markReady();
console.log(status);
~~~

Expected output

~~~text
pending
ready
~~~

Why it works this way: ESM links imports to export bindings rather than copying the initial value. The specification defines module environments and linking/evaluation as separate stages.

> **Common misconception** An import is a mutable local variable containing a copied value. Imported bindings are read-only to the importer and live with the exporter.

> **Interview Question** Why are static imports useful to tooling? **Model answer** Their dependencies are declared in syntax that tools can inspect before executing module bodies.

> **Interview Question** What does top-level await change? **Model answer** A module can be asynchronously evaluated, and modules depending on it wait for completion.

### Task: trace module evaluation

Create two modules and mark a log at each evaluation. Draw dependency arrows and predict the output before running. Hint: evaluate dependencies before the importing module body. Difficulty: Easy. Reference: [Chapter 06 tasks](../../solutions/ch06/tasks/evaluation.md).

## CommonJS and circular dependencies

CommonJS wraps a file in a function. require loads synchronously, returns exports, and caches a module by resolved filename. During a cycle, require can return the current partially initialized exports object. ESM uses live bindings and has different cycle behavior, including temporal-dead-zone failures when a binding is read before initialization. Avoid cycles by moving shared types/constants into a dependency-neutral module or inverting the dependency.

### Predict the output 1

<!-- source-file: solutions/ch06/examples/commonjs-cache/run.cjs -->
~~~js
const first = require("./counter.cjs");
first.count += 1;
const second = require("./counter.cjs");
console.log(first === second, second.count);
~~~

<details><summary>Answer and reasoning</summary>

true and 1. require resolves the same file to the cached module object. Both variables refer to the same exports object.
</details>

### Predict the output 2

<!-- source-file: solutions/ch06/examples/commonjs-cycle/a.cjs -->
~~~js
const b = require("./b.cjs");
exports.name = "a";
exports.seen = b.seen;
~~~

<details><summary>Answer and reasoning</summary>

This file alone prints nothing. When loaded through the companion entry, a starts evaluating and asks for b. b requires the in-progress a and receives its current exports object, which does not yet contain name. The exact resulting object is shown in the runnable entry experiment.
</details>

### Predict the output 3

<!-- source-file: solutions/ch06/examples/commonjs-cycle/run.cjs -->
~~~js
console.log(require("./a.cjs"));
~~~

<details><summary>Answer and reasoning</summary>

The output is an object whose name is a and whose seen value is undefined. a begins, then b reads a.name before a assigns it. Node returns the partial exports object during the cycle. a later assigns its fields.
</details>

~~~text
CommonJS require cache
resolved module ──► cached exports object
       ▲                     │
       └── repeated require ─┘ same object
cycle can observe the object before the first evaluation finishes
~~~

> **Common misconception** Circular imports always fail at load time. They may load and produce partially initialized or uninitialized values, which can be harder to diagnose.

> **Interview Question** What does CommonJS cache? **Model answer** It caches the module instance and exports object by resolved filename for subsequent require calls.

> **Interview Question** Why avoid circular dependencies? **Model answer** They make initialization order observable and can expose incomplete state. A clearer dependency direction is easier to test and maintain.

### Task: break a module cycle

Refactor the circular account/ledger modules by extracting shared event names and neutral interfaces into a third module. Hint: shared constants should not depend on either consumer. Difficulty: Medium. Reference: [Chapter 06 task](../../solutions/ch06/tasks/cycles.md).

## Package boundaries and dependency management

Node resolves relative ESM imports using explicit file extensions. Bare package imports are resolved using package metadata and Node's resolution rules. exports defines public package entry points and can have conditional ESM/CommonJS paths. imports defines package-internal aliases with keys beginning in #. npm semver ranges describe acceptable versions, while package-lock.json records exact resolutions for repeatable npm installation. npm workspaces let packages share one root install and link local packages. pnpm and yarn provide similar workspace concepts with different lockfile and installation layouts.

~~~text
consumer import
   ├── relative path ──► explicit file URL/path
   └── package name ───► package.json exports conditions ─► selected entry
package-lock.json records selected dependency graph for npm ci
~~~

~~~json
{
  "name": "@course/ledger-domain",
  "type": "module",
  "exports": {
    ".": { "types": "./dist/index.d.ts", "import": "./dist/index.js" },
    "./money": { "types": "./dist/money.d.ts", "import": "./dist/money.js" }
  },
  "imports": { "#internal/*": "./dist/internal/*.js" }
}
~~~

Check package status and advisories before upgrading. npm audit reports known advisories for the installed dependency tree, but it does not prove a package is safe. Review lockfile changes and package ownership, scripts, provenance, and transitive dependencies.

> **Rule of Thumb** Commit the lockfile and use npm ci in automated builds. Review dependency updates as code changes.

### Task: workspace design

Sketch workspaces for a domain library and HTTP app. State what the app may import and which package exports are public. Hint: expose stable subpaths instead of internal source paths. Difficulty: Medium. Reference: [Chapter 06 package task](../../solutions/ch06/tasks/workspaces.md).

## Chapter project: Multi-module plugin loader

Requirements: discover plugins from an explicit list, load with dynamic import, validate each plugin's exported name and run signature, isolate plugin errors, and preserve deterministic plugin order. Include one CommonJS compatibility adapter as a separate boundary. Non-functional requirements: no arbitrary filesystem scanning, no eval, node:test, and clear public module exports.

~~~text
ch06-plugin-loader/
├── package.json
├── README.md
├── src/loader.js
├── src/contracts.js
├── src/cli.js
├── plugins/summary.js
└── test/loader.test.js
~~~

- package.json declares ESM, exports, engines, scripts, and plugin entry list. It must not publish private internals.
- README.md defines the plugin contract and compatibility boundary.
- src/loader.js exports loadPlugins(specifiers) and runPlugins(plugins, input). It must not use eval.
- src/contracts.js exports validatePlugin(candidate). It must not load code.
- src/cli.js exports main() and runs the declared plugins.
- plugins/summary.js exports one plugin object matching the contract.
- test/loader.test.js covers valid, invalid, and throwing plugins without network access.

Build guide: define contract; validate plugin values at runtime; dynamically import only declared modules; catch each plugin failure with context; test ESM and compatibility paths; inspect exports map. Acceptance: npm test passes and npm start prints the summary plugin output. Stretch goals: add plugin API versioning; add a content hash allowlist; add a documented CJS adapter package. Reference: [solutions/ch06/project](../../solutions/ch06/project/README.md).

## Recap

- ESM imports are live, read-only bindings linked before evaluation.
- ESM dependencies evaluate before importer bodies.
- Top-level await makes module evaluation asynchronous.
- CommonJS require is synchronous and caches module exports.
- Cycles can expose partial initialization.
- exports controls package public entry points; imports defines internal aliases.
- Lockfiles and npm ci make installs repeatable, but security still needs review.

## Self-check quiz

1. Predict the output of the live-binding puzzle.
2. What can a CommonJS cycle expose?
3. How does package exports help a package author?
4. What is the practical purpose of package-lock.json?
5. What does top-level await do to dependent ESM modules?

<details><summary>Answers</summary>

1. pending, then ready. The imported binding is live.
2. A partially initialized exports object.
3. It defines supported public entry points and conditional resolution.
4. It records the resolved dependency graph for repeatable npm installs.
5. They wait for its asynchronous evaluation to complete.
</details>

## Further reading

- [MDN: JavaScript modules](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Modules)
- [ECMAScript specification](https://tc39.es/ecma262/) — search Source Text Module Record, linking, and evaluation.
- [javascript.info: Modules](https://javascript.info/modules-intro)
- [Node.js ESM documentation](https://nodejs.org/api/esm.html)
- [Node.js CommonJS documentation](https://nodejs.org/api/modules.html)
- [npm package.json](https://docs.npmjs.com/cli/v11/configuring-npm/package-json)
- [npm workspaces](https://docs.npmjs.com/cli/v11/using-npm/workspaces)
