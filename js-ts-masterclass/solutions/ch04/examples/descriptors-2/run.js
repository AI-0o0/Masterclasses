const account = { cents: 500 };
Object.defineProperty(account, "formatted", { get() { return "$" + (this.cents / 100).toFixed(2); } });
console.log(account.formatted);
account.cents = 725;
console.log(account.formatted);
