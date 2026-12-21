Promise.resolve("account")
  .then(() => {
    throw new Error("ledger read failed");
  })
  .catch((error) => {
    console.log("recovered", error.message);
    return "fallback";
  })
  .then((value) => console.log(value));
