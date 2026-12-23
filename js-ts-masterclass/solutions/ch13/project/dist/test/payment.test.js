import { describe, expect, expectTypeOf, it } from "vitest";
import { describePayment, parsePayment } from "../src/payment.js";
describe("payment union", () => {
    it("narrows state-specific fields and formats output", () => {
        const payment = {
            status: "posted",
            paymentId: "pay-8",
            ledgerSequence: 44,
        };
        expect(describePayment(payment)).toBe("sequence 44");
    });
    it("parses unknown boundary values", () => {
        expect(parsePayment({ status: "pending", paymentId: "pay-9" })).toEqual({
            status: "pending",
            paymentId: "pay-9",
        });
        expect(parsePayment({ status: "posted", paymentId: "pay-9" })).toBeUndefined();
        expect(parsePayment(null)).toBeUndefined();
    });
    it("keeps a literal status type", () => {
        expectTypeOf().toEqualTypeOf();
    });
});
//# sourceMappingURL=payment.test.js.map