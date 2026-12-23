import { Worker } from "node:worker_threads";
export function sumInWorker(limit) {
    return new Promise((resolve, reject) => {
        const worker = new Worker(new URL("./cpu-worker.js", import.meta.url), {
            workerData: limit,
        });
        worker.once("message", (value) => {
            if (typeof value === "number")
                resolve(value);
            else
                reject(new TypeError("worker returned a non-number result"));
        });
        worker.once("error", reject);
        worker.once("exit", (code) => {
            if (code !== 0)
                reject(new Error("worker exited with code " + code));
        });
    });
}
//# sourceMappingURL=worker.js.map