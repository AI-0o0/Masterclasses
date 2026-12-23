import {
  Counter,
  Registry,
  collectDefaultMetrics,
} from "@prometheus-io/client";

export const registry = new Registry();
collectDefaultMetrics({ register: registry });
export const transferCounter = new Counter({
  name: "ledgerly_transfer_total",
  help: "Accepted transfer operations",
  labelNames: ["currency", "outcome"] as const,
  registers: [registry],
});
