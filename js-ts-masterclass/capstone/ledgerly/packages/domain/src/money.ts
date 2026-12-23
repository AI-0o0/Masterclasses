const moneyBrand: unique symbol = Symbol("Money");

export type Currency = "USD" | "EUR" | "GBP";
export type MinorUnits = bigint & { readonly [moneyBrand]: "MinorUnits" };
export type Money = Readonly<{ minor: MinorUnits; currency: Currency }>;

export const MAX_MINOR_UNITS = 9_000_000_000_000_000_000n;

export function createMoney(minor: bigint, currency: Currency): Money {
  if (minor > MAX_MINOR_UNITS || minor < -MAX_MINOR_UNITS) {
    throw new RangeError("Money overflow");
  }
  return { minor: minor as MinorUnits, currency };
}

export function addMoney(left: Money, right: Money): Money {
  if (left.currency !== right.currency) throw new Error("Currency mismatch");
  return createMoney(left.minor + right.minor, left.currency);
}

export function subtractMoney(left: Money, right: Money): Money {
  if (left.currency !== right.currency) throw new Error("Currency mismatch");
  return createMoney(left.minor - right.minor, left.currency);
}

export function serializeMoney(value: Money): {
  minor: string;
  currency: Currency;
} {
  return { minor: value.minor.toString(), currency: value.currency };
}
