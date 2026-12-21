import { mapConcurrent } from "../../project/src/client.js";
const ids = ["pay-1", "pay-2", "pay-3"];
const results = await mapConcurrent(ids, 2, async (id) => id.toUpperCase());
for (const result of results) console.log(result);
