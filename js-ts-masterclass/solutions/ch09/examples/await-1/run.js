async function load() {
  console.log("load start");
  await 0;
  console.log("load resumed");
}
load();
console.log("caller continues");
