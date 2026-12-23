import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
const result = await execFileAsync(process.execPath, [
  "-e",
  "console.log(process.argv[1])",
  "payment batch",
]);
console.log(result.stdout.trim());
