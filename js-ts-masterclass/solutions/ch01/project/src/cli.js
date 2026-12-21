import { convertDistance } from "./conversion.js";

export function main(argv) {
  if (argv.length !== 3) {
    console.error("Usage: converter <value> <km|mi> <km|mi>");
    return 2;
  }
  const value = Number(argv[0]);
  try {
    const result = convertDistance(value, argv[1], argv[2]);
    console.log(
      argv[0] + " " + argv[1] + " = " + result.toFixed(6) + " " + argv[2],
    );
    return 0;
  } catch (error) {
    console.error(
      error instanceof Error ? error.message : "Unknown conversion failure",
    );
    return 1;
  }
}

if (
  process.argv[1] &&
  import.meta.url === new URL(process.argv[1], "file:").href
) {
  process.exitCode = main(process.argv.slice(2));
}
