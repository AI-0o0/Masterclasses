import assert from "node:assert/strict";
import { Readable } from "node:stream";
import { test } from "node:test";
import { createStringSink, processLogStream } from "../src/processor.js";

test("normalizes valid records and skips malformed lines", async () => {
  const chunks = [];
  const stats = await processLogStream(
    Readable.from([
      Buffer.from(
        '{"timestamp":"t1","level":"info","message":" paid ","paymentId":"pay-1"}\n',
      ),
      Buffer.from("broken\n"),
      Buffer.from('{"timestamp":"t2","level":"warn","message":"retry"}'),
    ]),
    createStringSink(chunks),
  );
  assert.deepEqual(stats, { accepted: 2, malformed: 1 });
  assert.equal(
    chunks.join(""),
    '{"timestamp":"t1","level":"INFO","message":"paid","paymentId":"pay-1"}\n' +
      '{"timestamp":"t2","level":"WARN","message":"retry"}\n',
  );
});

test("preserves a UTF-8 character split between byte chunks", async () => {
  const bytes = Buffer.from(
    '{"timestamp":"t","level":"info","message":"café"}',
  );
  const split = bytes.indexOf(0xc3) + 1;
  const chunks = [];
  const stats = await processLogStream(
    Readable.from([bytes.subarray(0, split), bytes.subarray(split)]),
    createStringSink(chunks),
  );
  assert.equal(stats.accepted, 1);
  assert.equal(
    chunks.join(""),
    '{"timestamp":"t","level":"INFO","message":"café"}\n',
  );
});

test("ignores blank lines and counts invalid field shapes", async () => {
  const chunks = [];
  const stats = await processLogStream(
    Readable.from(['\n{}\n{"timestamp":"t","level":"info","message":"ok"}\n']),
    createStringSink(chunks),
  );
  assert.deepEqual(stats, { accepted: 1, malformed: 1 });
  assert.equal(chunks.length, 1);
});
