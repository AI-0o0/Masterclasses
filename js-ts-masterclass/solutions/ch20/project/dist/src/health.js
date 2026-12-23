export async function readiness(checks) {
    const [database, broker] = await Promise.all([
        checks.database(),
        checks.broker(),
    ]);
    return database && broker;
}
export function liveness() {
    return true;
}
//# sourceMappingURL=health.js.map