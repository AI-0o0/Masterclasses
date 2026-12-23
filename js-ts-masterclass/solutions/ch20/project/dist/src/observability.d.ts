import { AsyncLocalStorage } from "node:async_hooks";
import { type Logger } from "pino";
import { Counter, Registry } from "@prometheus-io/client";
export type RequestContext = Readonly<{
    requestId: string;
}>;
export declare const requestContext: AsyncLocalStorage<Readonly<{
    requestId: string;
}>>;
export declare function createLogger(level: string): Logger;
export declare function loggerForRequest(logger: Logger): Logger;
export declare function createMetrics(): {
    registry: Registry<import("@prometheus-io/client").RegistryContentType>;
    requests: Counter<"method" | "status">;
};
