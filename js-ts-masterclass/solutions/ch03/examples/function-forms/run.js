function formatTransfer(id, currency = "USD", ...labels) {
  return id + " " + currency + " [" + labels.join(",") + "]";
}
const quote = (amount) => amount * 2;
console.log(formatTransfer("tr-9", undefined, "priority", "review"));
console.log(quote(12));
