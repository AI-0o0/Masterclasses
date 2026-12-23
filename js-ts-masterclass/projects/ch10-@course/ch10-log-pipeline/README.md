# Chapter 10 project: streaming payment-log normalizer

## Overview and learning goals

Build a Node.js CLI that reads newline-delimited JSON without loading the complete input into memory. Practice byte decoding, Transform streams, pipeline error propagation, backpressure, argument parsing, filesystem streams, and deterministic tests.

## Functional requirements

1. Accept one input NDJSON path and an optional output path.
2. Read with a readable file stream and write with a writable file stream or stdout.
3. Require string timestamp, level, and message properties. Optional paymentId must be a string.
4. Normalize level to uppercase and trim message whitespace.
5. Emit one valid JSON object per accepted record, followed by a newline.
6. Skip malformed records and report accepted and malformed counts to stderr.
7. Handle a final line without newline and UTF-8 code points split between chunks.
8. Return exit code 2 for invalid CLI usage and 1 for processing errors.

## Non-functional requirements

Keep memory bounded by stream high-water marks and one incomplete line. Use node:stream/promises pipeline for connected stages. Do not concatenate untrusted commands into a shell invocation. Tests must not depend on network, wall-clock delays, or global filesystem paths.

## File structure

```text
project/
├── package.json
├── README.md
├── src/
│   ├── cli.js
│   └── processor.js
└── test/
    ├── fixtures/
    │   └── payments.ndjson
    └── processor.test.js
```

## File-by-file description

- package.json: ESM package engine and test/lint/format/build scripts. It must not contain application code or unrelated dependencies.
- README.md: specification, commands, tree, milestones, and acceptance conditions. It must not include a complete reference implementation.
- src/processor.js: exports createLogTransform(stats), processLogStream(source, destination, stats), and createStringSink(chunks). It owns decoding, line boundaries, validation, normalization, output encoding, and pipeline wiring. It must not parse process arguments, open fixed paths, log to the console, or perform network I/O.
- src/cli.js: validates command-line shape, opens file streams, invokes processLogStream, and sets process.exitCode. It must not reimplement record parsing or buffer the complete file.
- test/fixtures/payments.ndjson: representative fixture with valid and malformed rows. It must not contain secrets or environment-specific paths.
- test/processor.test.js: node:test coverage for normalization, malformed lines, final unterminated lines, and chunk-split UTF-8. It must not use network services or timing sleeps.

## Step-by-step build guide

1. Define the record boundary and accepted output shape. Keep runtime checks at the JSON boundary.
2. Use StringDecoder so a multibyte UTF-8 character split between Buffers is retained correctly.
3. Keep an incomplete trailing line between transform calls and parse complete lines as they arrive.
4. Build a readable-object-mode Transform and count accepted and malformed records.
5. Serialize records with a second Transform and connect stages with pipeline.
6. Add a CLI using parseArgs and createReadStream/createWriteStream.
7. Test chunk-split UTF-8, malformed rows, blank rows, and final lines without a newline.
8. Run formatting, lint, build, and test commands. Confirm peak memory does not grow with total input size.

## Acceptance criteria

```bash
npm test
npm run lint
npm run format:check
npm run build
node src/cli.js test/fixtures/payments.ndjson
```

The test command reports three passing tests. The CLI emits two normalized JSON lines and writes accepted=2 malformed=1 to stderr. Each command exits with status zero for the checked fixture.

## Stretch goals

- Add --max-record-bytes and reject oversized lines without unbounded buffering.
- Add a summary JSON output file through an explicitly configured stream.
- Add an abort signal for operator-requested cancellation and prove connected streams close cleanly.
