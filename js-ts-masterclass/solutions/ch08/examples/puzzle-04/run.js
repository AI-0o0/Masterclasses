Promise.resolve().then(() => {
  console.log("promise A");
  queueMicrotask(() => console.log("microtask C"));
});
Promise.resolve().then(() => console.log("promise B"));
