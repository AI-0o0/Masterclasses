import { mapConcurrent } from "../project/src/client.js";

export function traceRecovery(request) {
  const trace = [];
  return request
    .catch((error) => {
      trace.push(error.message);
      return "cached";
    })
    .then((value) => [...trace, value]);
}

export async function recoverFailure(operation) {
  try {
    return await operation();
  } catch (error) {
    return `recovered: ${error.message}`;
  }
}

export async function serviceDashboard(services) {
  const outcomes = await Promise.allSettled(
    services.map(async ({ check }) => check()),
  );
  return outcomes.map((outcome, index) => ({
    name: services[index].name,
    status: outcome.status,
    ...(outcome.status === "fulfilled"
      ? { value: outcome.value }
      : { error: String(outcome.reason?.message ?? outcome.reason) }),
  }));
}

export function boundedLookups(ids, limit, lookup, signal) {
  return mapConcurrent(ids, limit, lookup, signal);
}
