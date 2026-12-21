const values = await Promise.all([
  new Promise((resolve) => setTimeout(() => resolve("slow"), 5)),
  Promise.resolve("fast"),
]);
console.log(values.join(","));
