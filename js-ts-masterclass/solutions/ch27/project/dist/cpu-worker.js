import { parentPort, workerData } from "node:worker_threads";
import { sumTo } from "./metrics.js";
if (parentPort === null)
    throw new Error("CPU worker needs a parent port");
parentPort.postMessage(sumTo(workerData));
//# sourceMappingURL=cpu-worker.js.map