import { readFile } from "node:fs";
readFile(new URL(import.meta.url), () => {
  setTimeout(() => console.log("timer from I/O"), 0);
  setImmediate(() => console.log("immediate from I/O"));
});
