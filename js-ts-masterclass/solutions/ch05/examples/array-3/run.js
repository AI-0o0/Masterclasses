const values = [3, 1, 2];
const sorted = values.toSorted((a, b) => a - b);
const changed = sorted.with(0, 9);
console.log(values.join(""), sorted.join(""), changed.join(""));
