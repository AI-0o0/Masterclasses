import { AsyncLocalStorage } from "node:async_hooks";
import pino, {} from "pino";
import { Counter, Registry } from "@prometheus-io/client";
export const requestContext = new AsyncLocalStorage();
export function createLogger(level) {
    return pino({ level, base: null });
}
export function loggerForRequest(logger) {
    const context = requestContext.getStore();
    return context ? logger.child({ requestId: context.requestId }) : logger;
}
export function createMetrics() {
    const registry = new Registry();
    const requests = new Counter({
        name: "http_requests_total",
        help: "HTTP requests by bounded method and status labels",
        labelNames: ["method", "status"],
        registers: [registry],
    });
    return { registry, requests };
}
//# sourceMappingURL=observability.js.map