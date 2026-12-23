const tasks = [
  Promise.resolve("account"),
  Promise.reject(new Error("offline")),
];
const results = await Promise.allSettled(tasks);
console.log(results.map((result) => result.status).join(","));
