import { createServer } from "node:http";

const server = createServer((_request, response) => {
  response.writeHead(200, { "content-type": "text/plain" });
  response.end("ok");
});
server.listen(0, "127.0.0.1");
await new Promise((resolve) => server.once("listening", resolve));
try {
  const address = server.address();
  if (address === null || typeof address === "string")
    throw new Error("Expected TCP address");
  const response = await fetch("http://127.0.0.1:" + address.port + "/health");
  console.log(response.status, await response.text());
} finally {
  await new Promise((resolve, reject) =>
    server.close((error) => (error ? reject(error) : resolve())),
  );
}
