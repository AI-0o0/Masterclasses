const payment = {
  get then() {
    console.log("read then");
    return (resolve, reject) => {
      console.log("call then");
      resolve(Promise.resolve("posted"));
      reject(new Error("late"));
    };
  },
};
const outcome = Promise.resolve(payment).finally(() => "replacement");
console.log("caller");
console.log(await outcome);
