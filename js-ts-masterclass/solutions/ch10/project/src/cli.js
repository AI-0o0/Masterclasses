import { createReadStream, createWriteStream } from "node:fs";
import { parseArgs } from "node:util";
import { processLogStream } from "./processor.js";

const { values, positionals } = parseArgs({
  allowPositionals: true,
  options: { output: { type: "string", short: "o" } },
});
if (positionals.length !== 1) {
  console.error("Usage: node src/cli.js INPUT.ndjson [--output OUTPUT.ndjson]");
  process.exitCode = 2;
} else {
  const source = createReadStream(positionals[0]);
  const destination = values.output
    ? createWriteStream(values.output)
    : process.stdout;
  try {
    const stats = await processLogStream(source, destination);
    console.error(
      "accepted=" + stats.accepted + " malformed=" + stats.malformed,
    );
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exitCode = 1;
  }
}
