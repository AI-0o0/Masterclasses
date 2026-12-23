const replica = Promise.withResolvers();
const reads = [replica.promise, Promise.reject(new Error("offline"))];
const first = Promise.race(reads).catch((error) => error.message);
const usable = Promise.any(reads);
console.log("race", await first);
replica.resolve("balance");
console.log("any", await usable);
try {
  await Promise.any([Promise.reject("east"), Promise.reject("west")]);
} catch (error) {
  console.log(error.name, error.errors.join(","));
}
