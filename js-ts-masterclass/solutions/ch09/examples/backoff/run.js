import { getJson } from "../../project/src/client.js";

let calls = 0;
const payment = await getJson("local", {
  fetchImpl: async () => {
    calls += 1;
    if (calls < 3) return new Response(null, { status: 503 });
    return Response.json({ id: "pay-7" });
  },
  sleep: async (ms) => console.log("wait", ms),
});
console.log(payment.id, calls);
