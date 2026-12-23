export interface RuntimeConfig {
  readonly port: number;
  readonly mode: "development" | "test" | "production";
}

export function parsePort(input: string | undefined): number {
  if (input === undefined) return 3000;
  if (!/^\d+$/.test(input)) throw new Error("PORT must contain decimal digits");
  const port = Number(input);
  if (!Number.isInteger(port) || port < 1 || port > 65_535) {
    throw new Error("PORT must be between 1 and 65535");
  }
  return port;
}

export function readRuntimeConfig(
  env: Record<string, string | undefined>,
): RuntimeConfig {
  const rawMode = env.NODE_ENV ?? "development";
  if (
    rawMode !== "development" &&
    rawMode !== "test" &&
    rawMode !== "production"
  ) {
    throw new Error("NODE_ENV must be development, test, or production");
  }
  return { port: parsePort(env.PORT), mode: rawMode };
}
