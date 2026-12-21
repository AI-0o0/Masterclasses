import { pathToFileURL } from "node:url";

export function parseArgs(argv) {
  if (argv.length === 0) return { mode: "help" };
  if (argv.length === 1 && argv[0] === "--help") return { mode: "help" };
  if (argv.length === 1 && argv[0] === "--check") return { mode: "check" };
  return { mode: "invalid", option: argv[0] };
}

export function supportsRuntime(version) {
  const major = Number.parseInt(version.split(".")[0] ?? "0", 10);
  return Number.isInteger(major) && major >= 26;
}

export function main(argv) {
  const parsed = parseArgs(argv);
  if (parsed.mode === "help") {
    console.log("Usage: toolcheck --check | --help");
    return 0;
  }
  if (parsed.mode === "invalid") {
    console.error("Unknown option: " + (parsed.option ?? "(missing)"));
    return 2;
  }
  if (supportsRuntime(process.versions.node)) {
    console.log("runtime=ok");
    return 0;
  }
  console.error("runtime=unsupported");
  return 1;
}

if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  process.exitCode = main(process.argv.slice(2));
}
