"use strict";
const wallet = { balance: 7, read() { return this.balance; } };
console.log(wallet.read());
