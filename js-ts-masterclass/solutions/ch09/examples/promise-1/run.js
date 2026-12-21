const promise = new Promise((resolve) => {
  console.log("executor");
  resolve("saved");
});
promise.then((value) => console.log("reaction", value));
console.log("caller");
