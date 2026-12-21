const root = new Error("connection reset");
const wrapped = new Error("could not load account", { cause: root });
console.log(wrapped.message, wrapped.cause.message);
