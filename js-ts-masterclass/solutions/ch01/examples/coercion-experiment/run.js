const amount = {
  valueOf() { return 6; },
  toString() { return "toString:six"; },
};
console.log(amount + 1);
console.log(String(amount));
console.log(Object.is(NaN, NaN), Object.is(0, -0), NaN === NaN);
