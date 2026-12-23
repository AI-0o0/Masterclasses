import { AsyncLocalStorage } from "node:async_hooks";

type RequestContext = Readonly<{ requestId: string }>;
const context = new AsyncLocalStorage<RequestContext>();

function currentRequestId(): string {
  const store = context.getStore();
  if (!store) throw new Error("request context missing");
  return store.requestId;
}

async function handlePayment(requestId: string): Promise<void> {
  await context.run({ requestId }, async () => {
    console.log("start " + currentRequestId());
    await Promise.resolve();
    console.log("database " + currentRequestId());
  });
}

await Promise.all([handlePayment("req-a"), handlePayment("req-b")]);
