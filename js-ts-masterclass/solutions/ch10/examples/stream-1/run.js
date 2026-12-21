import { Writable } from "node:stream";
const sink = new Writable({
  highWaterMark: 1,
  write(_chunk, _encoding, callback) {
    callback();
  },
});
console.log(sink.write("x"));
