# Resilient payment-file processor

## Overview and learning goals

Build an NDJSON CLI that distinguishes infrastructure failures from malformed records. Practice stable error codes, causes, file boundaries, and regression tests.

## Functional requirements

1. Read input, output, and report paths from positional arguments.
2. Accept a string id and an integer amountMinor represented as a string.
3. Continue after malformed lines and report their one-based line number and code.
4. Write accepted records as NDJSON and rejected rows as JSON.
5. Exit 2 for incorrect usage and 1 for file I/O errors.

## Non-functional requirements

Use Node built-ins. Preserve file-system errors as causes. Do not log payment contents on failure. Test temporary files and remove them in finally.

## File structure

```text
project/
├── README.md
├── package.json
├── src/
│   ├── cli.js
│   ├── errors.js
│   └── processor.js
└── test/
    └── processor.test.js
```

## File-by-file description

| File                   | Responsibility and exports                                                                        | Must not contain                        |
| ---------------------- | ------------------------------------------------------------------------------------------------- | --------------------------------------- |
| package.json           | ESM metadata and start, test, lint, format:check, build scripts                                   | Business logic                          |
| README.md              | Requirements and milestones                                                                       | Implementation bodies                   |
| src/errors.js          | InputReadError(path, cause), OutputWriteError(path, cause)                                        | File I/O                                |
| src/processor.js       | parseRecord(line, lineNumber), processText(text), processFiles(inputPath, outputPath, reportPath) | CLI argument handling or secret logging |
| src/cli.js             | Parse args and call processFiles                                                                  | Record validation                       |
| test/processor.test.js | Test parser, file outputs, and cause chain                                                        | Production exports                      |

## Step-by-step build guide

1. Define typed-in-practice error objects with stable codes and causes.
2. Implement parseRecord as a pure function.
3. Track one-based line numbers and continue after rejected rows.
4. Translate read and write errors at their I/O boundaries.
5. Add usage and process exit-code behavior.
6. Test through temporary files and guaranteed cleanup.

## Acceptance criteria

Run npm test, npm run lint, npm run format:check, and npm run build. Three tests must pass. A valid record followed by malformed JSON produces accepted=1 rejected=1.

## Stretch goals

- Limit line length and reject oversized input.
- Stream large files with readline instead of buffering all text.
- Add a per-currency total after the record schema includes currency.
