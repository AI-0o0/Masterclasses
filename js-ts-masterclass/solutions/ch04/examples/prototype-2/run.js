function Account(id) { this.id = id; }
Account.prototype.kind = "wallet";
const account = new Account("ac-7");
account.kind = "vault";
console.log(account.kind, Account.prototype.kind, account instanceof Account);
