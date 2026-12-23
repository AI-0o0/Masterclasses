export function nearestRank(
  values: readonly number[],
  percentile: number,
): number {
  if (values.length === 0)
    throw new RangeError("at least one sample is required");
  if (percentile <= 0 || percentile > 1)
    throw new RangeError("percentile must be in (0, 1]");
  const sorted = [...values].sort((left, right) => left - right);
  const index = Math.ceil(percentile * sorted.length) - 1;
  const value = sorted[index];
  if (value === undefined) throw new Error("percentile index missing");
  return value;
}

const delays = [8, 2, 5, 1, 13];
console.log("p50 ms", nearestRank(delays, 0.5));
console.log("p95 ms", nearestRank(delays, 0.95));
