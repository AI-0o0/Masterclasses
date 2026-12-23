import { setTimeout as wait } from "node:timers/promises";

const controller = new AbortController();
const work = wait(1000, "done", { signal: controller.signal });
console.log(await Promise.race([work, "stop waiting"]));
console.log("aborted?", controller.signal.aborted);
controller.abort();
console.log(await work.catch((error) => error.name));
