Promise.resolve().then(() => {
  console.log("first reaction");
  process.nextTick(() => console.log("nextTick requested inside reaction"));
});
Promise.resolve().then(() => console.log("second reaction"));
