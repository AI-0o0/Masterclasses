export interface RuntimeConfig {
    readonly port: number;
    readonly mode: "development" | "test" | "production";
}
export declare function parsePort(input: string | undefined): number;
export declare function readRuntimeConfig(env: Record<string, string | undefined>): RuntimeConfig;
