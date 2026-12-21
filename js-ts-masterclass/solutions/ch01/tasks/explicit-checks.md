# Explicit checks answer

~~~js
function isAccountId(value) {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0;
}
~~~

This accepts zero and rejects empty strings, null, and undefined. If IDs are strings, validate their grammar instead of coercing.
