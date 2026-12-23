import { z } from "zod";
const schema = z.object({
    NODE_ENV: z
        .enum(["development", "test", "production"])
        .default("development"),
    PORT: z
        .string()
        .regex(/^\d+$/)
        .transform(Number)
        .pipe(z.number().int().min(1).max(65_535)),
    DATABASE_URL: z.string().url(),
    LOG_LEVEL: z
        .enum(["fatal", "error", "warn", "info", "debug", "trace"])
        .default("info"),
});
export function parseConfig(input) {
    return schema.parse(input);
}
//# sourceMappingURL=config.js.map