/* global describe, test, expect */
import { AuthService } from "../dist/auth.service.js";

describe("refresh-token family rotation", () => {
  test("rotates once and rejects reuse", async () => {
    const refreshToken = "refresh-token-for-test";
    let revoked = false;
    const client = {
      async query(sql) {
        if (sql.startsWith("SELECT r.id")) {
          return {
            rows: [
              {
                id: "00000000-0000-4000-8000-000000000101",
                tenant_id: "00000000-0000-4000-8000-000000000102",
                user_id: "00000000-0000-4000-8000-000000000103",
                family_id: "00000000-0000-4000-8000-000000000104",
                expires_at: new Date(Date.now() + 60_000),
                revoked_at: revoked ? new Date() : null,
                role: "admin",
              },
            ],
          };
        }
        if (sql.startsWith("UPDATE refresh_tokens SET revoked_at = now()")) {
          revoked = true;
        }
        return { rows: [] };
      },
      release() {},
    };
    const pool = {
      connect: async () => client,
    };
    const service = new AuthService(pool, {
      JWT_SECRET: "x".repeat(32),
    });
    const first = await service.refresh(refreshToken);
    expect(first.refreshToken).not.toBe(refreshToken);
    await expect(service.refresh(refreshToken)).rejects.toThrow(
      "Refresh token reuse detected",
    );
  });
});
