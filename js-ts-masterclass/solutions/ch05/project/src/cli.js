import { analyzeText } from "./analyze.js";

export async function readInput(stream = process.stdin) {
  const chunks = [];
  let length = 0;
  for await (const chunk of stream) {
    length += chunk.length;
    if (length > 100000) throw new RangeError("input exceeds maximum length");
    chunks.push(chunk);
  }
  return Buffer.concat(chunks).toString("utf8");
}

export async function main() {
  try {
    const input = await readInput();
    console.log(JSON.stringify(analyzeText(input)));
    return 0;
  } catch (error) {
    console.error(error instanceof Error ? error.message : "Unknown failure");
    return 1;
  }
}

if (
  process.argv[1] &&
  import.meta.url === new URL(process.argv[1], "file:").href
) {
  process.exitCode = await main();
}
