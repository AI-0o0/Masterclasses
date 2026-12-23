import { describe, expect, it } from "vitest";
import { parsePort, readRuntimeConfig } from "../src/config.js";
describe("configuration parser", () => {
    it("uses defaults and parses an explicit port", () => {
        expect(readRuntimeConfig({})).toEqual({ port: 3000, mode: "development" });
        expect(parsePort("8080")).toBe(8080);
    });
    it.each(["0", "65536", "12x", " 80", ""])("rejects invalid port %j", (input) => {
        expect(() => parsePort(input)).toThrow();
    });
    it("rejects an unsupported mode", () => {
        expect(() => readRuntimeConfig({ NODE_ENV: "staging" })).toThrow(/NODE_ENV/);
    });
});
//# sourceMappingURL=config.test.js.map