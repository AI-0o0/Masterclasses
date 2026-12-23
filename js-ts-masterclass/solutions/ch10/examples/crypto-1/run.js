import { createHash, randomUUID } from "node:crypto";

const id = randomUUID();
const digest = createHash("sha256")
  .update("request-id:" + id)
  .digest("hex");
console.log(id.length, digest.length);
