import { parseArgs } from "node:util";
const result = parseArgs({
  args: ["--currency", "USD", "--dry-run"],
  options: { currency: { type: "string" }, "dry-run": { type: "boolean" } },
});
console.log(result.values.currency, result.values["dry-run"]);
