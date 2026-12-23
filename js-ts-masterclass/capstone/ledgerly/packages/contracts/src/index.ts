import { z } from "zod";

export const currencySchema = z.enum(["USD", "EUR", "GBP"]);
export const transferRequestSchema = z
  .object({
    fromAccountId: z.uuid().toLowerCase(),
    toAccountId: z.uuid().toLowerCase(),
    currency: currencySchema,
    amountMinor: z
      .string()
      .regex(/^[1-9][0-9]*$/)
      .max(19)
      .refine((s) => s.length < 19 || s <= "9000000000000000000"),
  })
  .strict()
  .refine((value) => value.fromAccountId !== value.toAccountId, {
    message: "Transfer accounts must differ",
  });

export type TransferRequest = z.infer<typeof transferRequestSchema>;

export const registerRequestSchema = z.strictObject({
  organizationName: z.string().trim().min(2).max(120),
  email: z.email().max(320),
  password: z.string().min(12).max(256),
});

export const loginRequestSchema = z.strictObject({
  organizationId: z.string().uuid(),
  email: z.email().max(320),
  password: z.string().min(1).max(256),
});

export const accountRequestSchema = z.strictObject({
  ownerId: z.string().uuid(),
  currency: currencySchema,
  fundingAmountMinor: z.literal("0").default("0"),
});

export const webhookRequestSchema = z.strictObject({
  destination: z.url(),
  events: z.array(z.string().min(1).max(128)).min(1).max(30),
  secret: z.string().min(32).max(256),
});
