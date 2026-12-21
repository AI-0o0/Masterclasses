async function authorize() {
  console.log("inside before await");
  await Promise.resolve();
  console.log("inside after await");
}
console.log("caller before");
authorize();
console.log("caller after");
