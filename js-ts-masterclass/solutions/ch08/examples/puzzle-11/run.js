let remaining = 3;
function microtask() {
  console.log("job " + remaining);
  remaining -= 1;
  if (remaining > 0) queueMicrotask(microtask);
}
queueMicrotask(microtask);
setTimeout(() => console.log("timer"), 0);
