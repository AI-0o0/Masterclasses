async function* payments() {
  console.log("open");
  yield "pay-1";
  console.log("resume");
}
const cursor = payments();
console.log("created");
console.log((await cursor.next()).value);
console.log((await cursor.next()).done);
