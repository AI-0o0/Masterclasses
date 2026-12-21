import assert from "node:assert/strict";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { InputReadError } from "../src/errors.js";
import { processFiles, processText } from "../src/processor.js";

test("processText accepts valid rows and reports malformed rows", () => {
  const result = processText('{"id":"pay-1","amountMinor":"250"}\n{bad}\n');
  assert.deepEqual(result.accepted, [{ id: "pay-1", amountMinor: "250" }]);
  assert.deepEqual(result.rejected, [{ lineNumber: 2, code: "INVALID_JSON" }]);
});

test("processFiles writes accepted rows and a rejection report", async () => {
  const directory = await mkdtemp(join(tmpdir(), "payment-processor-"));
  try {
    const input = join(directory, "input.ndjson");
    const output = join(directory, "accepted.ndjson");
    const report = join(directory, "rejected.json");
    await writeFile(input, '{"id":"pay-2","amountMinor":"700"}\n');
    await processFiles(input, output, report);
    assert.equal(
      await readFile(output, "utf8"),
      '{"id":"pay-2","amountMinor":"700"}\n',
    );
    assert.equal(await readFile(report, "utf8"), "[]\n");
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
});

test("input errors preserve the original cause", async () => {
  await assert.rejects(
    processFiles("/missing-payment-input", "/tmp/out", "/tmp/report"),
    (error) => error instanceof InputReadError && error.cause instanceof Error,
  );
});
