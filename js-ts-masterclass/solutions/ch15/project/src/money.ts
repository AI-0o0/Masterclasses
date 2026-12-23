declare const moneyBrand: unique symbol;

export type Currency = "USD" | "EUR";
export type Money = Readonly<{
  minor: bigint & { readonly [moneyBrand]: "MoneyMinor" };
  currency: Currency;
}>;

const MAX_MINOR = 9_000_000_000_000_000_000n;

function checkedMinor(value: bigint): Money["minor"] {
  if (value > MAX_MINOR || value < -MAX_MINOR)
    throw new RangeError("Money overflow");
  return value as Money["minor"];
}

export function money(minor: bigint, currency: Currency): Money {
  return { minor: checkedMinor(minor), currency };
}

export function addMoney(left: Money, right: Money): Money {
  if (left.currency !== right.currency) throw new Error("Currency mismatch");
  return money(checkedMinor(left.minor + right.minor), left.currency);
}

export function serializeMoney(value: Money): {
  minor: string;
  currency: Currency;
} {
  return { minor: value.minor.toString(), currency: value.currency };
}
