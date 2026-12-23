import { setTimeout as wait } from "node:timers/promises";

export async function mapConcurrent(items, limit, worker, signal) {
  if (!Number.isInteger(limit) || limit < 1) {
    throw new RangeError("limit must be a positive integer");
  }
  signal?.throwIfAborted();
  const results = new Array(items.length);
  let nextIndex = 0;
  let stopped = false;
  async function runWorker() {
    while (!stopped && nextIndex < results.length) {
      signal?.throwIfAborted();
      const index = nextIndex++;
      try {
        results[index] = await worker(items[index], index, signal);
        signal?.throwIfAborted();
      } catch (error) {
        stopped = true;
        throw error;
      }
    }
  }
  const count = Math.min(limit, items.length);
  await Promise.all(Array.from({ length: count }, () => runWorker()));
  return results;
}

export async function retry(operation, options = {}) {
  const {
    attempts = 3,
    delayMs = 100,
    sleep = (ms, signal) => wait(ms, undefined, { signal }),
    shouldRetry = () => true,
    signal,
  } = options;
  if (!Number.isSafeInteger(attempts) || attempts < 1) {
    throw new RangeError("attempts must be a positive integer");
  }
  if (!Number.isInteger(delayMs) || delayMs < 0 || delayMs > 30000) {
    throw new RangeError("delayMs must be an integer from 0 to 30000");
  }
  let delay = delayMs;
  for (let attempt = 1; ; attempt += 1) {
    signal?.throwIfAborted();
    try {
      const result = await operation(attempt, signal);
      signal?.throwIfAborted();
      return result;
    } catch (error) {
      signal?.throwIfAborted();
      if (attempt === attempts || !shouldRetry(error)) throw error;
      await sleep(delay, signal);
      delay = Math.min(30000, delay * 2);
    }
  }
}

class HttpError extends Error {
  constructor(status) {
    super(`HTTP ${status}`);
    this.status = status;
  }
}

export async function getJson(url, options = {}) {
  const {
    fetchImpl = fetch,
    signal,
    timeoutMs = 5000,
    attempts,
    delayMs,
    sleep,
  } = options;
  if (!Number.isInteger(timeoutMs) || timeoutMs < 1 || timeoutMs > 2147483647) {
    throw new RangeError("timeoutMs must be a positive 32-bit timer delay");
  }
  signal?.throwIfAborted();
  const deadline = new AbortController();
  const combined = signal
    ? AbortSignal.any([signal, deadline.signal])
    : deadline.signal;
  // One budget covers every attempt, body read and backoff, not just headers.
  const timer = setTimeout(() => {
    deadline.abort(new DOMException("Request timed out", "TimeoutError"));
  }, timeoutMs);
  try {
    return await retry(
      async () => {
        const response = await fetchImpl(url, {
          method: "GET",
          signal: combined,
        });
        if (!response.ok) {
          await response.body?.cancel();
          throw new HttpError(response.status);
        }
        return response.json();
      },
      {
        attempts,
        delayMs,
        sleep,
        signal: combined,
        shouldRetry: (error) =>
          error instanceof HttpError && [502, 503, 504].includes(error.status),
      },
    );
  } catch (error) {
    combined.throwIfAborted();
    throw error;
  } finally {
    clearTimeout(timer);
  }
}
