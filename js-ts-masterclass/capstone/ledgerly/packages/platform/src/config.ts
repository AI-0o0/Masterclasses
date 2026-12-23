import { z } from "zod";

const configSchema = z.object({
  NODE_ENV: z
    .enum(["development", "test", "production"])
    .default("development"),
  PORT: z.coerce.number().int().min(1).max(65_535).default(3000),
  DATABASE_URL: z.url(),
  NATS_URL: z.url().default("nats://127.0.0.1:4222"),
  JWT_SECRET: z.string().min(32),
  WEBHOOK_KEY: z
    .base64()
    .refine((value) => Buffer.from(value, "base64").length === 32),
});

export type LedgerlyConfig = z.infer<typeof configSchema>;

export function parseConfig(input: NodeJS.ProcessEnv): LedgerlyConfig {
  return configSchema.parse(input);
}
