process.on("unhandledRejection", (error) => {
  console.log("async rejection:", error.message);
});
async function readBalance() {
  throw new Error("ledger unavailable");
}
try {
  readBalance();
  console.log("request started");
} catch {
  console.log("caught");
}
