import { readFile } from "node:fs/promises";
console.log("start");
const text = await readFile(new URL(import.meta.url), "utf8");
console.log("loaded", text.includes("console.log"));
Promise.resolve().then(() => console.log("reaction"));
console.log("after scheduling reaction");
