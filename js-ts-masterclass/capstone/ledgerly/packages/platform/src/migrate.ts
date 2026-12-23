import { readFile, readdir } from "node:fs/promises";
import { createHash } from "node:crypto";
import { Client } from "pg";
import { drizzle } from "drizzle-orm/node-postgres";
import { sql } from "drizzle-orm";

const client = new Client({ connectionString: process.env.DATABASE_URL });
await client.connect();
try {
  await drizzle(client).transaction(async (tx) => {
    await tx.execute(sql`select pg_advisory_xact_lock(29001)`);
    await tx.execute(
      sql`create table if not exists schema_versions(name text primary key, checksum text not null)`,
    );
    const dir = new URL("../migrations/", import.meta.url);
    for (const name of (await readdir(dir))
      .filter((n) => n.endsWith(".sql"))
      .sort()) {
      const source = await readFile(new URL(name, dir), "utf8");
      const checksum = createHash("sha256").update(source).digest("hex");
      const applied = await tx.execute(
        sql`select checksum from schema_versions where name=${name}`,
      );
      if (applied.rows.length) {
        if (applied.rows[0]?.checksum !== checksum)
          throw Error(`Changed migration: ${name}`);
        continue;
      }
      await client.query(source);
      await tx.execute(
        sql`insert into schema_versions values(${name},${checksum})`,
      );
    }
    for (const role of ["ledger_api", "ledger_worker"]) {
      const password = process.env[role.toUpperCase() + "_PASSWORD"];
      if (!password) continue;
      if (!/^[a-f0-9]{64}$/.test(password))
        throw Error("Expected 32 random bytes in hex");
      await client.query(`ALTER ROLE ${role} LOGIN PASSWORD '${password}'`);
    }
  });
} finally {
  await client.end();
}
