const account = {
  balance: 80,
  readLater() { return () => this.balance; },
};
const callback = account.readLater();
const detached = account.readLater;
console.log(callback());
try { detached()(); }
catch (error) { console.log(error.name); }
