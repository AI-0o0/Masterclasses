import { createInterface } from "node:readline";
import { Readable } from "node:stream";

const lines = createInterface({ input: Readable.from(["one\ntwo\n"]) });
for await (const line of lines) console.log(line);
