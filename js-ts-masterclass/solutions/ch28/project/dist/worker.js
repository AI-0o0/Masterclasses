import { setTimeout as delay } from "node:timers/promises";
const stop = new AbortController();
process.once("SIGTERM", () => stop.abort());
process.once("SIGINT", () => stop.abort());
while (!stop.signal.aborted) {
    await delay(1_000, undefined, { signal: stop.signal }).catch(() => undefined);
}
console.log("worker drained");
//# sourceMappingURL=worker.js.map