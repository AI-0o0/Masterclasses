import { readFile } from "node:fs";

export async function traceMicrotasks() {
  const events = ["stack:start"];
  Promise.resolve().then(() => events.push("microtask:promise"));
  queueMicrotask(() => events.push("microtask:queueMicrotask"));
  events.push("stack:end");
  await new Promise((resolve) => setImmediate(resolve));
  return events;
}

export async function traceIoPhases() {
  const events = [];
  await new Promise((resolve, reject) => {
    readFile(new URL(import.meta.url), (error) => {
      if (error) {
        reject(error);
        return;
      }
      let completed = 0;
      const finish = () => {
        completed += 1;
        if (completed === 2) resolve();
      };
      setTimeout(() => {
        events.push("io:timer");
        finish();
      }, 0);
      setImmediate(() => {
        events.push("io:immediate");
        finish();
      });
    });
  });
  return events;
}

export async function buildTrace() {
  return [...(await traceMicrotasks()), ...(await traceIoPhases())];
}
