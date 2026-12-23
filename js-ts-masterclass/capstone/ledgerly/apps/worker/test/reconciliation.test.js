/* global describe, test, expect */
import { ReconciliationService } from "../dist/reconciliation.service.js";

describe("reconciliation", () => {
  test("records a passed run without rewriting ledger history", async () => {
    let queries = 0;
    const client = {
      async query(sql) {
        queries += 1;
        if (sql.startsWith("SELECT id, status")) return { rows: [] };
        if (sql.startsWith("INSERT INTO reconciliation_runs"))
          return { rows: [{ id: "run-1" }] };
        if (sql.startsWith("SELECT a.currency")) return { rows: [] };
        if (sql.startsWith("SELECT tenant_id,currency")) return { rows: [] };
        if (sql.startsWith("SELECT count")) return { rows: [{ count: "0" }] };
        if (sql.startsWith("SELECT tenant_id,currency,sum"))
          return { rows: [] };
        return { rows: [] };
      },
      release() {},
    };
    const result = await new ReconciliationService({
      connect: async () => client,
    }).runDaily("2026-12-23");
    expect(result.status).toBe("passed");
    expect(queries).toBeGreaterThan(5);
  });
});
