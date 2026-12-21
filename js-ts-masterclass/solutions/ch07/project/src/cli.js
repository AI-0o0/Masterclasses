import { processFiles } from "./processor.js";

const [inputPath, outputPath, reportPath] = process.argv.slice(2);
if (!inputPath || !outputPath || !reportPath) {
  console.error("Usage: node src/cli.js INPUT OUTPUT REPORT");
  process.exitCode = 2;
} else {
  try {
    const result = await processFiles(inputPath, outputPath, reportPath);
    console.log(
      "accepted=" +
        result.accepted.length +
        " rejected=" +
        result.rejected.length,
    );
  } catch (error) {
    console.error((error.code ?? "PROCESSING_FAILED") + ": " + error.message);
    process.exitCode = 1;
  }
}
