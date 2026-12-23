import pino from "pino";
import { currentRequestContext } from "./request-context.js";

export const logger = pino({
  level: process.env.LOG_LEVEL ?? "info",
  mixin() {
    const context = currentRequestContext();
    return context === undefined
      ? {}
      : { requestId: context.requestId, tenantId: context.tenantId };
  },
});
