import { Pool } from "pg";
import { createHealthServer } from "./server.js";
const port = Number(process.env.PORT ?? 3000);
const databaseUrl = process.env.DATABASE_URL;
if (databaseUrl === undefined)
    throw new Error("DATABASE_URL is required");
const pool = new Pool({ connectionString: databaseUrl });
const server = createHealthServer(async () => {
    await pool.query("SELECT 1");
});
server.listen(port, "0.0.0.0");
async function shutdown() {
    await new Promise((resolve, reject) => {
        server.close((error) => {
            if (error)
                reject(error);
            else
                resolve();
        });
    });
    await pool.end();
}
process.once("SIGTERM", () => void shutdown());
process.once("SIGINT", () => void shutdown());
//# sourceMappingURL=api.js.map