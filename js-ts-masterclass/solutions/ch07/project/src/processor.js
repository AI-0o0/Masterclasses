import { readFile, writeFile } from "node:fs/promises";
import { InputReadError, OutputWriteError } from "./errors.js";

export function parseRecord(line, lineNumber) {
  let record;
  try {
    record = JSON.parse(line);
  } catch {
    return { ok: false, lineNumber, code: "INVALID_JSON" };
  }
  if (
    record === null ||
    typeof record !== "object" ||
    typeof record.id !== "string" ||
    typeof record.amountMinor !== "string" ||
    !/^-?\d+$/.test(record.amountMinor)
  ) {
    return { ok: false, lineNumber, code: "INVALID_RECORD" };
  }
  return {
    ok: true,
    value: { id: record.id, amountMinor: record.amountMinor },
  };
}

export function processText(text) {
  const accepted = [];
  const rejected = [];
  for (const [index, line] of text.split(/\r?\n/).entries()) {
    if (line.trim() === "") continue;
    const result = parseRecord(line, index + 1);
    if (result.ok) accepted.push(result.value);
    else rejected.push({ lineNumber: result.lineNumber, code: result.code });
  }
  return { accepted, rejected };
}

export async function processFiles(inputPath, outputPath, reportPath) {
  let input;
  try {
    input = await readFile(inputPath, "utf8");
  } catch (cause) {
    throw new InputReadError(inputPath, cause);
  }
  const result = processText(input);
  try {
    await writeFile(
      outputPath,
      result.accepted.map(JSON.stringify).join("\n") + "\n",
    );
    await writeFile(
      reportPath,
      JSON.stringify(result.rejected, null, 2) + "\n",
    );
  } catch (cause) {
    throw new OutputWriteError(outputPath, cause);
  }
  return result;
}
