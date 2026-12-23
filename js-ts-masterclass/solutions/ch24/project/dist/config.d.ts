export declare function validateEnvironment(input: Record<string, unknown>): {
    NODE_ENV: "test" | "development" | "production";
    PORT: number;
    DATABASE_URL: string;
};
