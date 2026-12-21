setTimeout(() => {
  console.log("timer callback");
  process.nextTick(() => console.log("next tick from timer"));
  Promise.resolve().then(() => console.log("promise from timer"));
}, 0);
