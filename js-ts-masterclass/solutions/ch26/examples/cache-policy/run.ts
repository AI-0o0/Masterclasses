const cache = new Map<string, unknown>();
const tenant = "tenant-a";
const request = { method: "GET", path: "/v1/accounts/7", accept: "application/json" };
const key = `${tenant}:${request.method}:${request.path}:${request.accept}`;
cache.set(key, { balanceMinor: "2500" });
console.log("same tenant", cache.has(key));
console.log("other tenant", cache.has(`tenant-b:${request.method}:${request.path}:${request.accept}`));
console.log("post is cacheable", ["GET", "HEAD"].includes("POST"));
