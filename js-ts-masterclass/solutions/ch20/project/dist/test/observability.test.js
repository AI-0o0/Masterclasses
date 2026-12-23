import { describe, expect, it } from "vitest";
import { liveness, readiness } from "../src/health.js";
import { parseConfig } from "../src/config.js";
import { createMetrics } from "../src/observability.js";
describe("service observability", () => {
    it("parses environment once and applies safe defaults", () => {
        expect(parseConfig({ PORT: "4300", DATABASE_URL: "postgres://db/app" })
            .LOG_LEVEL).toBe("info");
    });
    it("fails startup configuration on a malformed port", () => {
        expect(() => parseConfig({ PORT: "nope", DATABASE_URL: "postgres://db/app" })).toThrow();
    });
    it("keeps liveness independent from dependencies", () => {
        expect(liveness()).toBe(true);
    });
    it("requires both dependencies for readiness", async () => {
        await expect(readiness({ database: async () => true, broker: async () => false })).resolves.toBe(false);
        await expect(readiness({ database: async () => true, broker: async () => true })).resolves.toBe(true);
    });
    it("exposes bounded metric labels", async () => {
        const { registry, requests } = createMetrics();
        requests.inc({ method: "GET", status: "200" });
        const text = await registry.metrics();
        expect(text).toContain('method="GET"');
        expect(text).toContain("http_requests_total");
    });
});
//# sourceMappingURL=observability.test.js.map