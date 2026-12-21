function* batches() {
  yield 1;
  yield 2;
}
const iterator = batches();
console.log(iterator.next().value, iterator.next().value, iterator.next().done);
