async function* readPostedEntries() {
  yield "pay-201";
  await Promise.resolve();
  yield "pay-202";
}

for await (const paymentId of readPostedEntries()) console.log(paymentId);
