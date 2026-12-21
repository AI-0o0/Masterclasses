"use strict";
function read(prefix) { return prefix + this.balance; }
const wallet = { balance: 7 };
console.log(read.call(wallet, "USD "));
console.log(read.apply(wallet, ["EUR "]));
