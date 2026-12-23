const endpoint = new URL(
  "/v1/accounts/ac-7",
  "https://ledger.example.test/api/",
);
endpoint.searchParams.set("limit", "20");
console.log(endpoint.href);
