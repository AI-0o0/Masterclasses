export function createFixedWindowLimiter({ limit, windowMs, now = Date.now }) {
  if (!Number.isInteger(limit) || limit < 1)
    throw new RangeError("limit must be positive");
  if (!Number.isFinite(windowMs) || windowMs <= 0) {
    throw new RangeError("windowMs must be positive");
  }
  const buckets = new Map();
  return {
    take(key) {
      const time = now();
      let bucket = buckets.get(key);
      if (!bucket || time >= bucket.startedAt + windowMs) {
        bucket = { startedAt: time, count: 0 };
        buckets.set(key, bucket);
      }
      if (bucket.count >= limit) return false;
      bucket.count += 1;
      return true;
    },
    clear(key) {
      return buckets.delete(key);
    },
  };
}
