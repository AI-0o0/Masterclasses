function makePair() {
  let current = "first";
  return { read: () => current, write: (value) => { current = value; } };
}
const pair = makePair();
pair.write("second");
console.log(pair.read());
