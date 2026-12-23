export type DependencyChecks = Readonly<{
    database: () => Promise<boolean>;
    broker: () => Promise<boolean>;
}>;
export declare function readiness(checks: DependencyChecks): Promise<boolean>;
export declare function liveness(): true;
