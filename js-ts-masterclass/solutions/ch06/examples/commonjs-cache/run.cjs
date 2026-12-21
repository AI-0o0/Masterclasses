const first = require("./counter.cjs");
first.count += 1;
const second = require("./counter.cjs");
console.log(first === second, second.count);
