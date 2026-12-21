function Receipt(id) { this.id = id; }
Receipt.prototype.label = function () { return this.id; };
const BoundReceipt = Receipt.bind({ id: "ignored" }, "rc-3");
console.log(new BoundReceipt().label());
