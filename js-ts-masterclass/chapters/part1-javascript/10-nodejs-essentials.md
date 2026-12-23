# 10 · Node.js Essentials

## Overview

Node gives JavaScript access to files, sockets, processes, cryptography, and streams. Backend reliability depends on understanding how these APIs own resources and how data flows through them. This chapter connects everyday Node modules to the event-loop model from the last chapter.

## Learning objectives

- Read and write files asynchronously with fs/promises and safe path handling.
- Explain Buffer as bytes and distinguish bytes from UTF-8 text characters.
- Build Readable, Transform, and Writable pipelines with backpressure.
- Use events, process arguments, signals, exit codes, child processes, and workers.
- Use built-in crypto, fetch, URL, parseArgs, and readline APIs.
- Process large files without buffering the entire input in memory.

## Files, paths, and bytes

Use node:fs/promises for ordinary asynchronous file work and node:path for platform-aware path operations. Resolve an untrusted filename beneath a known root and verify the result remains inside that root. A Buffer is a sequence of bytes. Encoding text into UTF-8 can require more bytes than JavaScript's UTF-16 code-unit length.

### Predict the output 1

<!-- source-file: solutions/ch10/examples/buffer-1/run.js -->

```js
const text = "A💳";
console.log(text.length, Buffer.byteLength(text, "utf8"));
```

<details><summary>Answer and reasoning</summary>

3 code units and 5 UTF-8 bytes. A occupies one UTF-16 code unit and one UTF-8 byte. The card symbol is a surrogate pair and uses four UTF-8 bytes.
</details>

### Predict the output 2

<!-- source-file: solutions/ch10/examples/args-1/run.js -->

```js
import { parseArgs } from "node:util";
const result = parseArgs({
  args: ["--currency", "USD", "--dry-run"],
  options: { currency: { type: "string" }, "dry-run": { type: "boolean" } },
});
console.log(result.values.currency, result.values["dry-run"]);
```

<details><summary>Answer and reasoning</summary>

USD true. parseArgs maps declared options into values. A boolean switch has no following string argument.
</details>

### Predict the output 3

<!-- source-file: solutions/ch10/examples/url-1/run.js -->

```js
const endpoint = new URL(
  "/v1/accounts/ac-7",
  "https://ledger.example.test/api/",
);
endpoint.searchParams.set("limit", "20");
console.log(endpoint.href);
```

<details><summary>Answer and reasoning</summary>

https://ledger.example.test/v1/accounts/ac-7?limit=20. A root-relative path replaces the base path. URL performs component-aware encoding and query management.
</details>

<!-- source-file: solutions/ch10/examples/buffer-1/run.js -->

```js
const text = "A💳";
console.log(text.length, Buffer.byteLength(text, "utf8"));
```

Expected output

```text
3 5
```

Why it works this way: filesystem APIs operate on paths and bytes. Converting to strings requires choosing an encoding. Avoid concatenating path strings manually and avoid using a string character count as a network or file byte count.

> **Common misconception** A filename beginning with a trusted directory string is necessarily inside that directory. Separators, dot-dot segments, and symlinks can escape a root. Resolve and validate paths, then constrain the actual filesystem operation.

> **Idiomatic way** Use file URLs or path.join for known paths, Buffer for bytes, and explicit encodings for text.

> **Interview Question** What does Buffer.byteLength measure? **Model answer** The number of bytes produced by encoding a string, which can differ from JavaScript string length.

### Task: safe fixture path

Build a helper that resolves an input name under a fixture directory and rejects traversal outside that root. Include nested allowed paths and dot-dot attempts. Hint: compare path.relative results after resolving both paths. Difficulty: Medium. Reference: [path task](../../solutions/ch10/tasks/paths.md).

## Everyday Node APIs

Files are byte streams even when a convenience API returns a string. fs/promises is a good fit for small bounded files. For a large file, create a Readable and process chunks instead of calling readFile. path.join and path.resolve handle platform separators, but path string checks alone do not neutralize symlink races. If an attacker can change the filesystem while you validate then open a path, use directory-relative APIs and permissions that prevent that mutation.

<!-- source-file: solutions/ch10/examples/fs-1/run.js -->

```js
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

const directory = await mkdtemp(join(tmpdir(), "node-course-"));
try {
  const filePath = join(directory, "note.txt");
  await writeFile(filePath, "payment queued\n", "utf8");
  const contents = await readFile(filePath, "utf8");
  console.log(contents.trim());
} finally {
  await rm(directory, { recursive: true, force: true });
}
```

Expected output

```text
payment queued
```

EventEmitter invokes listeners synchronously in registration order. It does not buffer an event for listeners attached later. For a one-time wait, use node:events once. For a repeating subscription, pair on with off or an AbortSignal and remove the listener when its owner is finished.

<!-- source-file: solutions/ch10/examples/events-1/run.js -->

```js
import { EventEmitter } from "node:events";

const paymentEvents = new EventEmitter();
paymentEvents.on("settled", (paymentId) => console.log("settled", paymentId));
paymentEvents.emit("settled", "pay-42");
```

Expected output

```text
settled pay-42
```

Use cryptographic randomness for identifiers exposed as secrets. Hashing is a one-way digest, not password storage. Node's built-in crypto provides primitives, while passwords should use a slow password-hashing algorithm such as Argon2 in the later authentication chapters.

<!-- source-file: solutions/ch10/examples/crypto-1/run.js -->

```js
import { createHash, randomUUID } from "node:crypto";

const id = randomUUID();
const digest = createHash("sha256")
  .update("request-id:" + id)
  .digest("hex");
console.log(id.length, digest.length);
```

Expected output

```text
36 64
```

Use execFile or spawn with an executable and a separate argument array. A shell command assembled from user input can turn data into shell syntax. child_process starts another process, while worker_threads start JavaScript workers in the same process with separate isolates and message passing. Workers are useful for CPU-heavy work, not for ordinary asynchronous file or socket I/O.

<!-- source-file: solutions/ch10/examples/child-process-1/run.js -->

```js
import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
const result = await execFileAsync(process.execPath, [
  "-e",
  "console.log(process.argv[1])",
  "payment batch",
]);
console.log(result.stdout.trim());
```

Expected output

```text
payment batch
```

<!-- source-file: solutions/ch10/examples/worker-1/run.js -->

```js
import {
  Worker,
  isMainThread,
  parentPort,
  workerData,
} from "node:worker_threads";
import { once } from "node:events";

if (isMainThread) {
  const worker = new Worker(new URL(import.meta.url), { workerData: [19, 23] });
  const [sum] = await once(worker, "message");
  console.log(sum);
} else {
  const [left, right] = workerData;
  parentPort.postMessage(left + right);
}
```

Expected output

```text
42
```

The process object is the boundary to argv, environment, signals, streams, and exit status. Treat argv and env as untrusted strings, validate them before use, and set process.exitCode so pending writes and cleanup can finish. A SIGTERM handler should stop accepting work, drain active work within a deadline, close dependencies, and then allow the process to exit.

Built-in fetch returns a Response and supports AbortSignal. It does not automatically throw for HTTP 4xx or 5xx statuses, so check response.ok. URL and URLSearchParams keep components separate and encode query values correctly.

<!-- source-file: solutions/ch10/examples/fetch-local-1/run.js -->

```js
import { createServer } from "node:http";

const server = createServer((_request, response) => {
  response.writeHead(200, { "content-type": "text/plain" });
  response.end("ok");
});
server.listen(0, "127.0.0.1");
await new Promise((resolve) => server.once("listening", resolve));
try {
  const address = server.address();
  if (address === null || typeof address === "string")
    throw new Error("Expected TCP address");
  const response = await fetch("http://127.0.0.1:" + address.port + "/health");
  console.log(response.status, await response.text());
} finally {
  await new Promise((resolve, reject) =>
    server.close((error) => (error ? reject(error) : resolve())),
  );
}
```

Expected output

```text
200 ok
```

readline can turn a readable byte stream into an async iterable of lines. The example below uses an in-memory source, but the same interface can read process.stdin. A for-await loop applies backpressure by asking for the next line only after the loop body finishes.

<!-- source-file: solutions/ch10/examples/readline-1/run.js -->

```js
import { createInterface } from "node:readline";
import { Readable } from "node:stream";

const lines = createInterface({ input: Readable.from(["one\ntwo\n"]) });
for await (const line of lines) console.log(line);
```

Expected output

```text
one
two
```

## Streams and backpressure

A stream moves data incrementally. Readable supplies chunks, Transform consumes and produces chunks, and Writable accepts chunks. When a writable buffer reaches its high-water mark, write returns false. The producer should pause until drain rather than keep buffering. pipeline connects stages, propagates errors, and handles teardown. Backpressure is a flow-control signal from a slower consumer to faster producers.

```text
Readable ──chunk──► Transform ──chunk──► Writable
   ▲                    │                    │
   └──── source slows when downstream write() returns false
                        └── drain means resume production
```

### Predict the output 1

<!-- source-file: solutions/ch10/examples/stream-1/run.js -->

```js
import { Writable } from "node:stream";
const sink = new Writable({
  highWaterMark: 1,
  write(_chunk, _encoding, callback) {
    setImmediate(callback);
  },
});
console.log(sink.write("x"));
sink.end();
```

<details><summary>Answer and reasoning</summary>

false. One byte equals the high-water mark. The return value tells the producer whether to keep writing now. It is not a success flag. The write was accepted, but the producer should wait for drain before producing more.
</details>

### Predict the output 2

<!-- source-file: solutions/ch10/examples/stream-2/run.js -->

```js
import { Readable, Transform, Writable } from "node:stream";
const result = [];
await new Promise((resolve, reject) => {
  const source = Readable.from(["pay-1", "pay-2"]);
  const upper = new Transform({
    transform(chunk, _encoding, callback) {
      callback(null, chunk.toString().toUpperCase());
    },
  });
  const sink = new Writable({
    write(chunk, _encoding, callback) {
      result.push(chunk.toString());
      callback();
    },
  });
  source.pipe(upper).pipe(sink).on("finish", resolve).on("error", reject);
});
console.log(result.join(","));
```

<details><summary>Answer and reasoning</summary>

PAY-1,PAY-2. The source emits two chunks, the transform maps each chunk, and the writable collects them in order. Each writable callback signals completion of its chunk.
</details>

### Predict the output 3

<!-- source-file: solutions/ch10/examples/readline-1/run.js -->

```js
import { createInterface } from "node:readline";
import { Readable } from "node:stream";

const lines = createInterface({ input: Readable.from(["one\ntwo\n"]) });
for await (const line of lines) console.log(line);
```

<details><summary>Answer and reasoning</summary>

one, then two on separate lines. readline parses a stream of bytes into line values. for await requests each line as it becomes available.
</details>

<!-- source-file: solutions/ch10/examples/stream-experiment/run.js -->

```js
import { Readable, Transform, Writable } from "node:stream";
import { pipeline } from "node:stream/promises";
const collected = [];
const uppercase = new Transform({
  transform(chunk, _encoding, callback) {
    callback(null, chunk.toString().toUpperCase());
  },
});
const sink = new Writable({
  write(chunk, _encoding, callback) {
    collected.push(chunk.toString());
    callback();
  },
});
await pipeline(Readable.from(["in", "cremental"]), uppercase, sink);
console.log(collected.join(""));
```

Expected output

```text
INCREMENTAL
```

Why it works this way: Node streams coordinate demand and completion. pipeline waits for completion, forwards errors, and destroys connected streams on failure. Manual pipe chains require more careful error propagation.

> **Common misconception** write returning false means the chunk was rejected. The chunk is accepted, but the producer should stop until drain.

> **Rule of Thumb** Prefer pipeline for production pipelines. Do not collect the complete readable input in an array when the file can exceed memory.

> **Interview Question** What is backpressure? **Model answer** A slower downstream stage signals an upstream producer to reduce or pause data production so buffers stay bounded.

> **Interview Question** Why prefer pipeline to chained pipe calls? **Model answer** It coordinates completion, errors, and teardown across the connected streams.

> **Interview Question** What should a producer do after write returns false? **Model answer** Stop writing until the writable emits drain, then resume.

### Task: transform bounded chunks

Create a Transform that replaces repeated whitespace in UTF-8 text. It must handle a word split across chunks and pass errors to pipeline. Hint: keep the unfinished suffix between transform calls. Difficulty: Hard. Reference: [stream task](../../solutions/ch10/tasks/streams.md).

## Processes, events, crypto, and network APIs

process.argv and process.env are untrusted input. Validate them at startup. Set process.exitCode after cleanup rather than calling process.exit while streams or logs may still need to flush. Handle SIGTERM for graceful shutdown. child_process can execute a separate program. Prefer execFile with an argument array over shell concatenation. worker_threads run JavaScript in separate isolates and exchange messages. Use node:crypto for secure random values, hashes, and signatures. Built-in fetch accepts AbortSignal and returns a Response whose body is a stream. URL and URLSearchParams avoid manual string concatenation.

node:util parseArgs parses a defined option schema and can reject unknown switches. Do not assume it validates the meaning of values: application-level validation still checks ranges, required options, and cross-field rules.

### Mid-chapter tasks

**Parse CLI input.** Use parseArgs to require an input file and optional dry-run flag. Reject unknown options and show usage. Difficulty: Easy. Reference: [CLI task](../../solutions/ch10/tasks/cli.md).

**Child process boundary.** Run a harmless Node child process using execFile and pass two arguments separately. Assert its output and exit status. Hint: do not invoke a shell. Difficulty: Medium. Reference: [process task](../../solutions/ch10/tasks/process.md).

## Chapter project: Log-processing stream pipeline

Build a streaming NDJSON processor that normalizes valid payment log records and counts malformed rows without holding the full file. See the [project specification](../../solutions/ch10/project/README.md) for signatures, all files, milestones, and acceptance tests.

## Recap

- Use fs/promises for straightforward asynchronous file operations.
- A Buffer stores bytes, not abstract characters.
- Streams process chunks and communicate demand through backpressure.
- pipeline handles stream errors and teardown.
- Validate environment and command-line input at the boundary.
- Avoid shell interpolation for child-process arguments.
- Use built-in crypto for randomness and cryptographic primitives.
- Stream large files so memory use stays bounded.

## Self-check quiz

1. Predict write's return value when the chunk reaches the high-water mark.
2. Why can Buffer.byteLength differ from string.length?
3. How should a producer react to write returning false?
4. Why is execFile with arguments safer than shell-concatenated input?
5. Why can process.exit cause lost output?

<details><summary>Answers</summary>

1. false. The chunk was accepted, and the producer should wait for drain.
2. They count different units: encoded bytes versus UTF-16 code units.
3. Stop writing and resume after drain.
4. The arguments are passed without interpreting shell metacharacters.
5. It can terminate before buffered output and cleanup finish. Set exitCode and let the process drain.

</details>

## Further reading

- [Node.js streams](https://nodejs.org/api/stream.html) and [stream/promises](https://nodejs.org/api/stream.html#promises-api)
- [Node.js fs](https://nodejs.org/api/fs.html), [Buffer](https://nodejs.org/api/buffer.html), [process](https://nodejs.org/api/process.html), and [worker_threads](https://nodejs.org/api/worker_threads.html)
- [Node.js crypto](https://nodejs.org/api/crypto.html), [fetch](https://nodejs.org/api/globals.html#fetch), [URL](https://nodejs.org/api/url.html), and [util.parseArgs](https://nodejs.org/api/util.html#utilparseargsconfig)
- [MDN: Streams API](https://developer.mozilla.org/en-US/docs/Web/API/Streams_API) for the general pull/pipe ideas. Node's stream classes use their own APIs.
- [ECMAScript async iteration](https://tc39.es/ecma262/#sec-async-iterator-interface) and [javascript.info: async iteration](https://javascript.info/async-iterators-generators)
