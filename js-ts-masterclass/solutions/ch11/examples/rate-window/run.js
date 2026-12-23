import { createFixedWindowLimiter } from "../../project/src/rate-limit.js";

let now = 1_000;
const limiter = createFixedWindowLimiter({
  limit: 2,
  windowMs: 50,
  now: () => now,
});
console.log(
  limiter.take("org-1"),
  limiter.take("org-1"),
  limiter.take("org-1"),
);
now += 50;
console.log(limiter.take("org-1"));
