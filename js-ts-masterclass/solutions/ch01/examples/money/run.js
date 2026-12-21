const cents = 1999n;
console.log(JSON.stringify({ currency: "USD", amountMinor: cents.toString() }));
