const order = [
  "middleware",
  "guard",
  "interceptor:before",
  "pipe",
  "handler",
  "interceptor:after",
];
console.log(order.join(" -> "));
