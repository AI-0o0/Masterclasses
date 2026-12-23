import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

const directory = await mkdtemp(join(tmpdir(), "node-course-"));
try {
  const filePath = join(directory, "note.txt");
  await writeFile(filePath, "payment queued\n", "utf8");
  const contents = await readFile(filePath, "utf8");
  console.log(contents.trim());
} finally {
  await rm(directory, { recursive: true, force: true });
}
