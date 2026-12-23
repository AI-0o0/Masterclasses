const trace: string[] = [];
const interceptor = async (name: string, next: () => Promise<unknown>) => {
  trace.push(`${name}:before`);
  try {
    return await next();
  } finally {
    trace.push(`${name}:after`);
  }
};
const timeout = (next: () => Promise<unknown>) => interceptor("timeout-guard", next);
const logging = (next: () => Promise<unknown>) => interceptor("logging", next);
const handler = async () => {
  trace.push("handler");
  return { status: "ok" };
};
const result = await timeout(() => logging(handler));
console.log(trace.join(" -> "));
console.log((result as { status: string }).status);
