export type DependencyChecks = Readonly<{
  database: () => Promise<boolean>;
  broker: () => Promise<boolean>;
}>;

export async function readiness(checks: DependencyChecks): Promise<boolean> {
  const [database, broker] = await Promise.all([
    checks.database(),
    checks.broker(),
  ]);
  return database && broker;
}

export function liveness(): true {
  return true;
}
