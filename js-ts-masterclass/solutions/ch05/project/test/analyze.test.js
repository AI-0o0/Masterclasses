import test from "node:test";
import assert from "node:assert/strict";
import { analyzeText, parseReference } from "../src/analyze.js";

test("counts grapheme clusters and normalizes comparison key", () => {
  const result = analyzeText("A👩‍💻é");
  assert.equal(result.graphemeCount, 3);
  assert.equal(result.comparisonKey, "A👩‍💻é");
});

test("parses bounded transaction references", () => {
  assert.deepEqual(parseReference("USD-250"), {
    currency: "USD",
    digits: "250",
  });
  assert.equal(parseReference("USD-" + "1".repeat(65)), null);
});

test("rejects excessive input", () => {
  assert.throws(() => analyzeText("x".repeat(100001)), RangeError);
});
