import assert from "node:assert/strict";
import test from "node:test";
import { getJson, mapConcurrent, retry } from "../src/client.js";

test("mapConcurrent preserves input order and respects the limit", async () => {
  let active = 0;
  let maximum = 0;
  const first = Promise.withResolvers();
  const finished = [];
  const result = await mapConcurrent([0, 1, 2], 2, async (index) => {
    active += 1;
    maximum = Math.max(maximum, active);
    if (index === 0) await first.promise;
    if (index === 2) first.resolve();
    finished.push(index);
    active -= 1;
    return index;
  });
  assert.deepEqual(result, [0, 1, 2]);
  assert.deepEqual(finished, [1, 2, 0]);
  assert.equal(maximum, 2);
});

test("mapConcurrent rejects an invalid limit and worker errors", async () => {
  await assert.rejects(
    mapConcurrent([1], 0, async (value) => value),
    RangeError,
  );
  await assert.rejects(
    mapConcurrent([1], 1, async () => {
      throw new Error("remote unavailable");
    }),
    /remote unavailable/,
  );
});

test("retry uses bounded attempts and injected sleep", async () => {
  let attempts = 0;
  const waits = [];
  const result = await retry(
    async () => {
      attempts += 1;
      if (attempts < 3) throw new Error("temporary");
      return "ok";
    },
    { attempts: 3, delayMs: 12, sleep: async (delay) => waits.push(delay) },
  );
  assert.equal(result, "ok");
  assert.equal(attempts, 3);
  assert.deepEqual(waits, [12, 24]);
});

test("empty batches do no work, and cancellation stops further claims", async () => {
  assert.deepEqual(await mapConcurrent([], 3, assert.fail), []);
  const controller = new AbortController();
  const seen = [];
  await assert.rejects(
    mapConcurrent(
      [1, 2],
      1,
      async (value, index, signal) => {
        assert.equal(signal, controller.signal);
        seen.push([value, index]);
        controller.abort(new Error("cancelled"));
      },
      controller.signal,
    ),
    /cancelled/,
  );
  assert.deepEqual(seen, [[1, 0]]);
});

test("a sibling already in flight cannot claim another item after failure", async () => {
  const pending = Promise.withResolvers();
  const seen = [];
  const batch = mapConcurrent([1, 2, 3], 2, async (id) => {
    seen.push(id);
    if (id === 1) throw new Error("stopped");
    await pending.promise;
  });
  await assert.rejects(batch, /stopped/);
  pending.resolve();
  await new Promise((resolve) => setImmediate(resolve));
  assert.deepEqual(seen, [1, 2]);
});

test("invalid bounds reject before starting work", async () => {
  await assert.rejects(retry(assert.fail, { attempts: 0 }), RangeError);
  await assert.rejects(retry(assert.fail, { delayMs: -1 }), RangeError);
  await assert.rejects(
    getJson("local", { timeoutMs: 0, fetchImpl: assert.fail }),
    RangeError,
  );
});

test("exhaustion preserves the final error and never sleeps after it", async () => {
  const waits = [];
  await assert.rejects(
    retry(
      async (attempt) => {
        throw new Error(`failure ${attempt}`);
      },
      {
        attempts: 3,
        delayMs: 20000,
        sleep: async (ms) => waits.push(ms),
      },
    ),
    /failure 3/,
  );
  assert.deepEqual(waits, [20000, 30000]);
});

test("GET discards transient response bodies and retries before decoding JSON", async () => {
  const unavailable = new Response("busy", { status: 503 });
  const calls = [];
  const value = await getJson("local", {
    fetchImpl: async (url, { method, signal }) => {
      calls.push([url, method, signal]);
      return calls.length === 1 ? unavailable : Response.json({ id: 7 });
    },
    sleep: async () => assert.equal(unavailable.bodyUsed, true),
  });
  assert.deepEqual(value, { id: 7 });
  assert.equal(calls.length, 2);
  assert.deepEqual(calls[0].slice(0, 2), ["local", "GET"]);
  assert.equal(calls[0][2], calls[1][2]);
});

test("permanent HTTP and decoding errors do not retry", async () => {
  await assert.rejects(
    getJson("local", {
      fetchImpl: async () => new Response(null, { status: 404 }),
      sleep: assert.fail,
    }),
    /HTTP 404/,
  );
  await assert.rejects(
    getJson("local", {
      fetchImpl: async () => new Response("invalid"),
      sleep: assert.fail,
    }),
    SyntaxError,
  );
});

test("a caller can cancel before the first request or during backoff", async () => {
  const controller = new AbortController();
  const reason = new Error("caller left");
  let calls = 0;
  await assert.rejects(
    getJson("local", {
      signal: controller.signal,
      fetchImpl: async () => {
        calls++;
        return new Response(null, { status: 502 });
      },
      sleep: async (ms, signal) => {
        assert.equal(ms, 100);
        controller.abort(reason);
        signal.throwIfAborted();
      },
    }),
    (error) => error === reason,
  );
  assert.equal(calls, 1);
  await assert.rejects(
    getJson("local", { signal: controller.signal, fetchImpl: assert.fail }),
    /caller left/,
  );
});

test("one timeout budget includes the retry delay and response body", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const reading = Promise.withResolvers();
  let calls = 0;
  const request = getJson("local", {
    timeoutMs: 10,
    sleep: async () => t.mock.timers.tick(7),
    fetchImpl: async (_, { signal }) => {
      if (++calls === 1) return new Response(null, { status: 504 });
      return {
        ok: true,
        json: () =>
          new Promise((resolve, reject) => {
            signal.addEventListener("abort", () => reject(signal.reason), {
              once: true,
            });
            reading.resolve(signal);
          }),
      };
    },
  });
  const signal = await reading.promise;
  assert.equal(signal.aborted, false);
  t.mock.timers.tick(3);
  assert.equal(signal.aborted, true);
  await assert.rejects(request, { name: "TimeoutError" });
  assert.equal(calls, 2);
});

test("success clears the timer", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  let observed;
  await getJson("local", {
    timeoutMs: 1,
    fetchImpl: async (_, { signal }) => {
      observed = signal;
      return Response.json(null);
    },
  });
  t.mock.timers.tick(1);
  assert.equal(observed.aborted, false);
});
