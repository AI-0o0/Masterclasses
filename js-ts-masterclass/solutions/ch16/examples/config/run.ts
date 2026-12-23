import { z } from "zod";

const configSchema = z.object({
  PORT: z
    .string()
    .regex(/^\d+$/)
    .transform(Number)
    .pipe(z.number().int().min(1).max(65_535)),
  NODE_ENV: z.enum(["development", "test", "production"]),
});
const config = configSchema.parse({ PORT: "4100", NODE_ENV: "test" });
console.log(config.PORT, config.NODE_ENV);
