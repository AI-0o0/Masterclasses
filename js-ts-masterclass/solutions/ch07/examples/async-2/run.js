async function readBalance() {
  throw new Error("ledger unavailable");
}
try {
  await readBalance();
} catch (error) {
  console.log(error.message);
}
