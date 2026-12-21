function Account(id) { this.id = id; }
Account.prototype.readId = function () { return this.id; };
const instance = new Account("ac-9");
console.log(Object.getPrototypeOf(instance) === Account.prototype, instance.readId());
