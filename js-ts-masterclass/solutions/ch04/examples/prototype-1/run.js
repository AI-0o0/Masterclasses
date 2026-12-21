const base = { currency: "USD" };
const account = Object.create(base);
console.log(account.currency, Object.hasOwn(account, "currency"));
