import { AsyncLocalStorage } from "node:async_hooks";
import { randomUUID } from "node:crypto";

export type RequestContext = Readonly<{ requestId: string; tenantId?: string }>;
const storage = new AsyncLocalStorage<RequestContext>();

export function runWithRequestContext<T>(
  values: Partial<RequestContext>,
  operation: () => T,
): T {
  const requestId = values.requestId ?? randomUUID();
  const context: RequestContext =
    values.tenantId === undefined
      ? { requestId }
      : { requestId, tenantId: values.tenantId };
  return storage.run(context, operation);
}

export function currentRequestContext(): RequestContext | undefined {
  return storage.getStore();
}
