const range = {
  *[Symbol.iterator]() {
    yield 2;
    yield 4;
    yield 6;
  },
};
console.log([...range].join(","));
