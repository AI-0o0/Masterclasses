declare module "legacy-payment-sdk" {
  export interface LegacyCharge {
    readonly reference: string;
    readonly amountMinor: number;
  }

  export function charge(
    input: LegacyCharge,
  ): Promise<{ readonly receipt: string }>;
}
