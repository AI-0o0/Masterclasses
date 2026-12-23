import { getJson, mapConcurrent } from "./client.js";

const ids = ["pay-1", "pay-2", "pay-3"];
const results = await mapConcurrent(ids, 2, async (id) => {
  const url = `data:application/json,${encodeURIComponent(JSON.stringify({ id }))}`;
  const payment = await getJson(url);
  return payment.id.toUpperCase();
});
for (const result of results) console.log(result);
