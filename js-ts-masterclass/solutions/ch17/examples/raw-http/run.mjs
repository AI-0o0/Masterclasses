import { createServer } from "node:http";

const server = createServer((request, response) => {
  response.writeHead(200, {
    "content-type": "application/json; charset=utf-8",
    "cache-control": "no-store",
  });
  response.end(JSON.stringify({ method: request.method, path: request.url }));
});
server.listen(0, "127.0.0.1");
await new Promise((resolve) => server.once("listening", resolve));
try {
  const address = server.address();
  if (!address || typeof address === "string") throw new Error("Expected TCP address");
  const response = await fetch("http://127.0.0.1:" + address.port + "/health");
  console.log(response.status, await response.text());
} finally {
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
}
