const callbacks = [];
function record(label) {
  callbacks.push(label);
  if (callbacks.length === 2) console.log(callbacks.toSorted().join(", "));
}
setImmediate(() => record("check phase"));
setTimeout(() => record("timer phase"), 0);
