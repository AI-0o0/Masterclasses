const userInput = "__proto__";
const allowedKeys = new Set(["name", "currency"]);
console.log("prototype key allowed", allowedKeys.has(userInput));

const retryable = new Set([408, 425, 429, 500, 502, 503, 504]);
console.log("429 retryable", retryable.has(429));
console.log("400 retryable", retryable.has(400));
