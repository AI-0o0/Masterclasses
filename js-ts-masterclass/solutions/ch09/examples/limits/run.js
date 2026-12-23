import { mapConcurrent } from "../../project/src/client.js";

const ids = [1, 2, 3];
async function read(id) {
  console.log("start", id);
  await Promise.resolve();
  console.log("end", id);
}
for (const id of ids) await read(id);
await Promise.all(ids.map(read));
await mapConcurrent(ids, 2, read);
