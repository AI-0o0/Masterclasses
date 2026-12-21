const stage = "module";
function show() {
  const stage = "function";
  { const stage = "block"; console.log(stage); }
  console.log(stage);
}
show();
console.log(stage);
