import test from "node:test";
import assert from "node:assert/strict";
import { loadPlugins, runPlugins } from "../src/loader.js";

test("loads only listed valid plugins and preserves order", async () => {
  const plugins = await loadPlugins([
    new URL("../plugins/summary.js", import.meta.url).href,
  ]);
  assert.deepEqual(
    plugins.map((plugin) => plugin.name),
    ["summary"],
  );
});

test("rejects invalid plugin modules", async () => {
  await assert.rejects(
    () => loadPlugins([new URL("./invalid-plugin.js", import.meta.url).href]),
    /Invalid plugin module/,
  );
});

test("isolates a plugin failure and continues", async () => {
  const results = await runPlugins(
    [
      {
        name: "broken",
        run() {
          throw new Error("plugin failed");
        },
      },
      {
        name: "ok",
        run() {
          return "done";
        },
      },
    ],
    {},
  );
  assert.deepEqual(
    results.map((result) => result.ok),
    [false, true],
  );
});
