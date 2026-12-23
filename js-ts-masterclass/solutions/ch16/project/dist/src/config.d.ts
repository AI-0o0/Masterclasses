import { z } from "zod";
export declare const configSchema: z.ZodObject<{
    PORT: z.ZodPipe<z.ZodPipe<z.ZodString, z.ZodTransform<number, string>>, z.ZodNumber>;
    DATABASE_URL: z.ZodString;
    NODE_ENV: z.ZodDefault<z.ZodEnum<{
        test: "test";
        development: "development";
        production: "production";
    }>>;
}, z.core.$strip>;
export type ConfigInput = z.input<typeof configSchema>;
export type Config = z.output<typeof configSchema>;
export declare function loadConfig(input: Record<string, string | undefined>): Config;
