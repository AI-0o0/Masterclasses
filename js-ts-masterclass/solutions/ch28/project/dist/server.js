import { createServer } from "node:http";
export function createHealthServer(checkDatabase) {
    return createServer(async (request, response) => {
        if (request.method === "GET" && request.url === "/health") {
            response.writeHead(200, { "content-type": "application/json" });
            response.end(JSON.stringify({ status: "ok" }));
            return;
        }
        if (request.method === "GET" && request.url === "/ready") {
            try {
                await checkDatabase();
                response.writeHead(200, { "content-type": "application/json" });
                response.end(JSON.stringify({ status: "ready" }));
            }
            catch {
                response.writeHead(503, { "content-type": "application/json" });
                response.end(JSON.stringify({ status: "not-ready" }));
            }
            return;
        }
        response.writeHead(404, { "content-type": "application/json" });
        response.end(JSON.stringify({ error: "not_found" }));
    });
}
//# sourceMappingURL=server.js.map