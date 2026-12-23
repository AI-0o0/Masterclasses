import { AsyncLocalStorage } from "node:async_hooks";
import pino, { type Logger } from "pino";
import { Counter, Registry } from "@prometheus-io/client";

export type RequestContext = Readonly<{ requestId: string }>;
export const requestContext = new AsyncLocalStorage<RequestContext>();

export function createLogger(level: string): Logger {
  return pino({ level, base: null });
}

export function loggerForRequest(logger: Logger): Logger {
  const context = requestContext.getStore();
  return context ? logger.child({ requestId: context.requestId }) : logger;
}

export function createMetrics() {
  const registry = new Registry();
  const requests = new Counter({
    name: "http_requests_total",
    help: "HTTP requests by bounded method and status labels",
    labelNames: ["method", "status"] as const,
    registers: [registry],
  });
  return { registry, requests };
}
