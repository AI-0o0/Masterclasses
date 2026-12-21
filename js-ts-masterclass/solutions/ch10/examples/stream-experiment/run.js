import { Readable, Transform, Writable } from "node:stream";
import { pipeline } from "node:stream/promises";
const collected = [];
const uppercase = new Transform({
  transform(chunk, _encoding, callback) {
    callback(null, chunk.toString().toUpperCase());
  },
});
const sink = new Writable({
  write(chunk, _encoding, callback) {
    collected.push(chunk.toString());
    callback();
  },
});
await pipeline(Readable.from(["in", "cremental"]), uppercase, sink);
console.log(collected.join(""));
