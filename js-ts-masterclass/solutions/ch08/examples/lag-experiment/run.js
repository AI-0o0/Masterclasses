import { monitorEventLoopDelay } from "node:perf_hooks";
const histogram = monitorEventLoopDelay({ resolution: 10 });
histogram.enable();
const start = performance.now();
const timerPromise = new Promise((resolve) =>
  setTimeout(() => resolve(performance.now()), 5),
);
while (performance.now() - start < 35) {}
const firedAt = await timerPromise;
await new Promise((resolve) => setTimeout(resolve, 25));
histogram.disable();
console.log("timer-waited-for-block", firedAt - start >= 35);
console.log("histogram-recorded-delay", histogram.max > 0);
