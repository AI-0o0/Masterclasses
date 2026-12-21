await Promise.resolve();
console.log("module body");
process.nextTick(() => console.log("nextTick"));
Promise.resolve().then(() => console.log("promise"));
