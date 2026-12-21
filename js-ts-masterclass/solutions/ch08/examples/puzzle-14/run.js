const thenable = {
  then(resolve) {
    console.log("then called");
    resolve("ready");
  },
};
async function inspect() {
  console.log("before");
  console.log("value", await thenable);
}
inspect();
console.log("after call");
