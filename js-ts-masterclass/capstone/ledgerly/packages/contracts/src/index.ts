import { z } from "zod";

export const currencySchema = z.enum(["USD", "EUR", "GBP"]);
export const transferRequestSchema = z
  .object({
    fromAccountId: z.string().uuid(),
    toAccountId: z.string().uuid(),
    currency: currencySchema,
    amountMinor: z.string().regex(/^[1-9][0-9]*$/).max(19),
  })
  .strict()
  .refine((value) => value.fromAccountId !== value.toAccountId, {
    message: "Transfer accounts must differ",
  });

export type TransferRequest = z.infer<typeof transferRequestSchema>;

export const registerRequestSchema = z.object({
  organizationName: z.string().trim().min(2).max(120),
  email: z.email().max(320),
  password: z.string().min(12).max(256),
});

export const loginRequestSchema = z.object({
  organizationId: z.string().uuid(),
  email: z.email().max(320),
  password: z.string().min(1).max(256),
});

export const accountRequestSchema = z.object({
  ownerId: z.string().uuid(),
  currency: currencySchema,
  fundingAmountMinor: z.string().regex(/^(0|[1-9][0-9]*)$/).max(19),
});

export const webhookRequestSchema = z.object({
  destination: z.url(),
  events: z.array(z.string().min(1).max(128)).min(1).max(30),
  secret: z.string().min(32).max(256),
});
