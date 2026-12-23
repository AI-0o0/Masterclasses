import { describe, expect, expectTypeOf, it } from "vitest";
import { loadConfig } from "../src/config.js";
describe("validated configuration", () => {
    it("parses environment strings and supplies defaults", () => {
        expect(loadConfig({ PORT: "4200", DATABASE_URL: "postgres://db/app" })).toEqual({
            PORT: 4200,
            DATABASE_URL: "postgres://db/app",
            NODE_ENV: "development",
        });
    });
    it("rejects invalid port and URL before app startup", () => {
        expect(() => loadConfig({ PORT: "0", DATABASE_URL: "not a URL" })).toThrow(/Invalid environment/);
    });
    it("distinguishes raw input from parsed output", () => {
        expectTypeOf().toEqualTypeOf();
        expectTypeOf().toEqualTypeOf();
    });
});
//# sourceMappingURL=config.test.js.map