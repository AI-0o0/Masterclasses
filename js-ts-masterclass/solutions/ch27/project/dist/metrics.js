import { monitorEventLoopDelay, performance } from "node:perf_hooks";
export function nearestRank(values, percentile) {
    if (values.length === 0)
        throw new RangeError("at least one sample is required");
    if (percentile <= 0 || percentile > 1)
        throw new RangeError("percentile must be in (0, 1]");
    const sorted = [...values].sort((left, right) => left - right);
    const index = Math.ceil(percentile * sorted.length) - 1;
    const value = sorted[index];
    if (value === undefined)
        throw new Error("percentile index missing");
    return value;
}
export function observeEventLoop(intervalMilliseconds = 20) {
    const histogram = monitorEventLoopDelay({ resolution: intervalMilliseconds });
    const initial = performance.eventLoopUtilization();
    histogram.enable();
    return {
        read() {
            const utilization = performance.eventLoopUtilization(initial);
            return {
                p95Milliseconds: histogram.percentile(95) / 1_000_000,
                utilization: utilization.utilization,
            };
        },
        stop() {
            histogram.disable();
        },
    };
}
export function sumTo(limit) {
    if (!Number.isSafeInteger(limit) || limit < 0)
        throw new RangeError("limit must be a non-negative safe integer");
    let total = 0;
    for (let value = 1; value <= limit; value += 1)
        total += value;
    return total;
}
//# sourceMappingURL=metrics.js.map