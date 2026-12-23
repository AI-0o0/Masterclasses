import { describe, expect, expectTypeOf, it } from "vitest";
import { addMoney, money, serializeMoney } from "../src/money.js";
import {
  err,
  flatMapResult,
  mapResult,
  ok,
  type Result,
} from "../src/result.js";

describe("Result and branded Money", () => {
  it("maps successful values and preserves errors", () => {
    expect(mapResult(ok(4), (value) => value * 2)).toEqual({
      ok: true,
      value: 8,
    });
    expect(mapResult(err("declined"), (value: number) => value * 2)).toEqual({
      ok: false,
      error: "declined",
    });
    expect(
      flatMapResult(ok("5"), (value) =>
        Number(value) > 0 ? ok(Number(value)) : err("invalid"),
      ),
    ).toEqual({ ok: true, value: 5 });
  });

  it("adds same-currency minor units and serializes BigInt safely", () => {
    const total = addMoney(money(125n, "USD"), money(75n, "USD"));
    expect(serializeMoney(total)).toEqual({ minor: "200", currency: "USD" });
  });

  it("checks currency and overflow", () => {
    expect(() => addMoney(money(1n, "USD"), money(1n, "EUR"))).toThrow(
      /Currency mismatch/,
    );
    expect(() => money(9_000_000_000_000_000_001n, "USD")).toThrow(RangeError);
  });

  it("keeps Result discriminated", () => {
    expectTypeOf<Result<number, string>["ok"]>().toEqualTypeOf<boolean>();
    const result = ok(2);
    if (result.ok) expectTypeOf(result.value).toEqualTypeOf<number>();
  });
});
