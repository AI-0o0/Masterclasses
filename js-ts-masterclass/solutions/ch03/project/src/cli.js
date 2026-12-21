import { createEmitter } from "./emitter.js";
import { composeMiddleware } from "./pipeline.js";

const emitter = createEmitter();
emitter.on("transfer", ({ id }) => console.log("audit " + id));
emitter.on("transfer", ({ id }) => console.log("notify " + id));
emitter.emit("transfer", { id: "tr-18" });

const run = composeMiddleware(
  [
    (context, next) => {
      context.trace.push("validate");
      return next();
    },
  ],
  (context) => {
    context.trace.push("handler");
    return context.trace.join(" -> ");
  },
);
console.log(run({ trace: [] }));
