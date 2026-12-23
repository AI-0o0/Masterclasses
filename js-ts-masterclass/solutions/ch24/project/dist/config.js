import { z } from "zod";
const configSchema = z.object({
    NODE_ENV: z
        .enum(["development", "test", "production"])
        .default("development"),
    PORT: z
        .string()
        .regex(/^\d+$/)
        .default("3000")
        .transform(Number)
        .pipe(z.number().int().min(1).max(65_535)),
    DATABASE_URL: z.string().url().default("postgres://localhost:5432/notes"),
});
export function validateEnvironment(input) {
    return configSchema.parse(input);
}
//# sourceMappingURL=config.js.map