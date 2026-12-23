const safeMethods = new Set(["GET", "HEAD", "OPTIONS"]);
const retryableStatus = 503;
console.log(safeMethods.has("GET"), safeMethods.has("DELETE"), retryableStatus);
