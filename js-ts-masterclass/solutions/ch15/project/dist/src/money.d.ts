declare const moneyBrand: unique symbol;
export type Currency = "USD" | "EUR";
export type Money = Readonly<{
    minor: bigint & {
        readonly [moneyBrand]: "MoneyMinor";
    };
    currency: Currency;
}>;
export declare function money(minor: bigint, currency: Currency): Money;
export declare function addMoney(left: Money, right: Money): Money;
export declare function serializeMoney(value: Money): {
    minor: string;
    currency: Currency;
};
export {};
