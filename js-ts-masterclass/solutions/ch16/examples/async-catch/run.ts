async function readTransfer(): Promise<string> {
  try {
    throw new Error("database unavailable");
  } catch (error: unknown) {
    return error instanceof Error
      ? "failed: " + error.message
      : "failed: unknown";
  }
}

console.log(await readTransfer());
