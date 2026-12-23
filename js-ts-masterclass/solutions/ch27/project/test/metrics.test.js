/* global describe, test, expect */
import { nearestRank, sumTo } from "../dist/metrics.js";
import { sumInWorker } from "../dist/worker.js";

describe("performance helpers", () => {
  test("computes nearest-rank percentiles without mutating samples", () => {
    const samples = [9, 1, 5, 3];
    expect(nearestRank(samples, 0.5)).toBe(3);
    expect(samples).toEqual([9, 1, 5, 3]);
  });

  test("rejects invalid sample configuration", () => {
    expect(() => nearestRank([], 0.95)).toThrow(RangeError);
    expect(() => nearestRank([1], 0)).toThrow(RangeError);
    expect(() => sumTo(-1)).toThrow(RangeError);
  });

  test("moves deterministic CPU work to a worker thread", async () => {
    await expect(sumInWorker(10_000)).resolves.toBe(50_005_000);
    expect(sumTo(100)).toBe(5_050);
  });
});
