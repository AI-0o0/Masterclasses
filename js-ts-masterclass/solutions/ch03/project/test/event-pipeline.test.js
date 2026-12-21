import test from "node:test";
import assert from "node:assert/strict";
import { createEmitter } from "../src/emitter.js";
import { composeMiddleware } from "../src/pipeline.js";

test("emitter calls listeners in order and unsubscribe works", () => {
  const emitter = createEmitter();
  const received = [];
  const removeFirst = emitter.on("transfer", (value) =>
    received.push("first:" + value),
  );
  emitter.on("transfer", (value) => received.push("second:" + value));
  assert.equal(emitter.emit("transfer", "tr-1"), 2);
  removeFirst();
  emitter.emit("transfer", "tr-2");
  assert.deepEqual(received, ["first:tr-1", "second:tr-1", "second:tr-2"]);
});

test("listener changes during emit affect the next dispatch", () => {
  const emitter = createEmitter();
  const received = [];
  let remove;
  remove = emitter.on("event", () => {
    received.push("first");
    remove();
    emitter.on("event", () => received.push("later"));
  });
  emitter.emit("event");
  assert.deepEqual(received, ["first"]);
  emitter.emit("event");
  assert.deepEqual(received, ["first", "later"]);
});

test("middleware runs in order and rejects repeated next", () => {
  const run = composeMiddleware(
    [
      (context, next) => {
        context.count += 1;
        return next();
      },
    ],
    (context) => context.count,
  );
  assert.equal(run({ count: 0 }), 1);
  const broken = composeMiddleware(
    [
      (context, next) => {
        next();
        return next();
      },
    ],
    () => undefined,
  );
  assert.throws(() => broken({}), /next called more than once/);
});
