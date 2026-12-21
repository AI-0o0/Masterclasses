import { loadPlugins, runPlugins } from "./loader.js";

export async function main() {
  const plugins = await loadPlugins([
    new URL("../plugins/summary.js", import.meta.url).href,
  ]);
  const results = await runPlugins(plugins, { entries: 3 });
  for (const result of results) console.log(result.name + ": " + result.value);
}

if (
  process.argv[1] &&
  import.meta.url === new URL(process.argv[1], "file:").href
) {
  await main();
}
