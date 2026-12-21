function walk(n) {
  if (n === 0) { console.log("base"); return; }
  console.log("enter " + n);
  walk(n - 1);
  console.log("exit " + n);
}
walk(2);
