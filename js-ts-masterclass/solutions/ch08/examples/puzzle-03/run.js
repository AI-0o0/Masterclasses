console.log("stack");
setTimeout(() => console.log("timer"), 0);
Promise.resolve().then(() => console.log("promise job"));
