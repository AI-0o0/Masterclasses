import { describe, expect, expectTypeOf, it } from "vitest";
import { describePayment, parsePayment, type Payment } from "../src/payment.js";

describe("payment union", () => {
  it("narrows state-specific fields and formats output", () => {
    expect(describePayment({ status: "pending", paymentId: "pay-7" })).toBe(
      "waiting pay-7",
    );
    expect(
      describePayment({
        status: "posted",
        paymentId: "pay-8",
        ledgerSequence: 44,
      }),
    ).toBe("sequence 44");
    expect(
      describePayment({
        status: "rejected",
        paymentId: "pay-9",
        reason: "insufficient funds",
      }),
    ).toBe("reason insufficient funds");
  });

  it("parses unknown boundary values", () => {
    expect(parsePayment({ status: "pending", paymentId: "pay-9" })).toEqual({
      status: "pending",
      paymentId: "pay-9",
    });
    expect(
      parsePayment({
        status: "rejected",
        paymentId: "pay-9",
        reason: "expired",
      }),
    ).toEqual({ status: "rejected", paymentId: "pay-9", reason: "expired" });
    expect(
      parsePayment({ status: "posted", paymentId: "pay-9" }),
    ).toBeUndefined();
    expect(parsePayment(null)).toBeUndefined();
  });

  it("keeps a literal status type", () => {
    expectTypeOf<Payment["status"]>().toEqualTypeOf<
      "pending" | "posted" | "rejected"
    >();
  });
});
