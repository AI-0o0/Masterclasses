import { createServer } from "node:http";
import { createNotesApp } from "./app.js";
const port = Number(process.env.PORT ?? 3000);
if (!Number.isInteger(port) || port < 1 || port > 65_535) {
    throw new Error("PORT must be a valid TCP port");
}
const server = createServer(createNotesApp());
server.listen(port, "0.0.0.0", () => {
    console.log("notes API listening on " + port);
});
//# sourceMappingURL=server.js.map