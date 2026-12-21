async function check() {
  console.log("before");
  await 42;
  console.log("after");
}
check();
console.log("outside");
