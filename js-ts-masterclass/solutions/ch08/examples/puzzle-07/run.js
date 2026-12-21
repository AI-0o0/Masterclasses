async function settle(label) {
  console.log(label + " start");
  await 0;
  console.log(label + " end");
}
settle("A");
settle("B");
