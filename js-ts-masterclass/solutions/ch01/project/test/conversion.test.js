import test from "node:test";
import assert from "node:assert/strict";
import {
  convertDistance,
  convertKilometersToMiles,
} from "../src/conversion.js";

test("converts ten kilometers to rounded miles", () => {
  assert.equal(convertKilometersToMiles(10), 6.213712);
});

test("zero remains zero", () => {
  assert.equal(convertDistance(0, "km", "mi"), 0);
});

test("rejects negative and non-finite distances", () => {
  assert.throws(() => convertDistance(-1, "km", "mi"), RangeError);
  assert.throws(() => convertDistance(Number.NaN, "km", "mi"), RangeError);
});

test("rejects unknown units", () => {
  assert.throws(() => convertDistance(1, "km", "yd"), TypeError);
});
