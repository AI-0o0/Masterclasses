async function* payments() {
  try {
    yield "pay-1";
    yield "pay-2";
  } finally {
    await Promise.resolve();
    console.log("closed");
  }
}
for await (const id of payments()) {
  console.log(id);
  break;
}
console.log("finished");
