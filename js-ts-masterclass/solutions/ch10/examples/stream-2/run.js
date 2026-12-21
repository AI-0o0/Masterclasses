import { Readable, Transform, Writable } from "node:stream";
const result = [];
await new Promise((resolve, reject) => {
  const source = Readable.from(["pay-1", "pay-2"]);
  const upper = new Transform({
    transform(chunk, _encoding, callback) {
      callback(null, chunk.toString().toUpperCase());
    },
  });
  const sink = new Writable({
    write(chunk, _encoding, callback) {
      result.push(chunk.toString());
      callback();
    },
  });
  source.pipe(upper).pipe(sink).on("finish", resolve).on("error", reject);
});
console.log(result.join(","));
