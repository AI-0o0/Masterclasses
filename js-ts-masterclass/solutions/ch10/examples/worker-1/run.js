import {
  Worker,
  isMainThread,
  parentPort,
  workerData,
} from "node:worker_threads";
import { once } from "node:events";

if (isMainThread) {
  const worker = new Worker(new URL(import.meta.url), { workerData: [19, 23] });
  const [sum] = await once(worker, "message");
  console.log(sum);
} else {
  const [left, right] = workerData;
  parentPort.postMessage(left + right);
}
