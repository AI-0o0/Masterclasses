const rows = ["first", "second"];
rows.forEach(async (row) => {
  await Promise.resolve();
  console.log(row);
});
console.log("caller done");
