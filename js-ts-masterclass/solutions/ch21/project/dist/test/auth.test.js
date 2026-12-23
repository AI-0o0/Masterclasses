import { describe, expect, it } from "vitest";
import { hashPassword, issueAccessToken, verifyAccessToken, verifyPassword, } from "../src/auth.js";
import { hasRole, isRetryableStatus, isSafeRedirect } from "../src/security.js";
describe("authentication and security boundaries", () => {
    it("hashes and verifies a password with Argon2id", async () => {
        const hash = await hashPassword("correct horse battery staple");
        expect(hash).toContain("$argon2id$");
        await expect(verifyPassword(hash, "correct horse battery staple")).resolves.toBe(true);
        await expect(verifyPassword(hash, "wrong password")).resolves.toBe(false);
    });
    it("rejects a weak password before hashing", async () => {
        await expect(hashPassword("short")).rejects.toThrow("at least 12");
    });
    it("issues and verifies an allow-listed HS256 access token", async () => {
        const token = await issueAccessToken("user-1", "a test secret with enough entropy", 1_700_000_000);
        const claims = await verifyAccessToken(token, "a test secret with enough entropy", 1_700_000_010);
        expect(claims.sub).toBe("user-1");
        expect(claims.role).toBe("operator");
    });
    it("rejects unsafe redirects and unknown roles", () => {
        expect(isSafeRedirect("https://app.example.test/return")).toBe(true);
        expect(isSafeRedirect("https://evil.example/steal")).toBe(false);
        expect(hasRole("auditor", ["admin", "operator"])).toBe(false);
    });
    it("classifies retryable transport statuses", () => {
        expect(isRetryableStatus(429)).toBe(true);
        expect(isRetryableStatus(400)).toBe(false);
    });
});
//# sourceMappingURL=auth.test.js.map