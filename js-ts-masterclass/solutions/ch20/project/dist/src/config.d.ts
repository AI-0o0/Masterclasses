import { z } from "zod";
declare const schema: z.ZodObject<{
    NODE_ENV: z.ZodDefault<z.ZodEnum<{
        test: "test";
        development: "development";
        production: "production";
    }>>;
    PORT: z.ZodPipe<z.ZodPipe<z.ZodString, z.ZodTransform<number, string>>, z.ZodNumber>;
    DATABASE_URL: z.ZodString;
    LOG_LEVEL: z.ZodDefault<z.ZodEnum<{
        error: "error";
        info: "info";
        fatal: "fatal";
        warn: "warn";
        debug: "debug";
        trace: "trace";
    }>>;
}, z.core.$strip>;
export type Config = z.output<typeof schema>;
export declare function parseConfig(input: Record<string, string | undefined>): Config;
export {};
