function describeInput(value: unknown): string {
  if (typeof value === "string") return value.toUpperCase();
  if (typeof value === "number") return String(value * 2);
  return "unsupported";
}

console.log(describeInput("paid"), describeInput(21), describeInput(null));
