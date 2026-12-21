const label = "outer";
function report() { console.log(label); }
function callFromHere() {
  const label = "caller";
  report();
}
callFromHere();
