class Base { label() { return "base"; } }
class Premium extends Base { label() { return super.label() + ":premium"; } }
const item = new Premium();
console.log(item.label(), Object.getPrototypeOf(item) === Premium.prototype);
