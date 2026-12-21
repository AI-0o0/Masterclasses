import { validatePlugin } from "./contracts.js";

export async function loadPlugins(specifiers) {
  const plugins = [];
  for (const specifier of specifiers) {
    const namespace = await import(specifier);
    const candidate = namespace.default ?? namespace.plugin;
    if (!validatePlugin(candidate))
      throw new TypeError("Invalid plugin module: " + specifier);
    plugins.push(candidate);
  }
  return plugins;
}

export async function runPlugins(plugins, input) {
  const results = [];
  for (const plugin of plugins) {
    try {
      results.push({
        name: plugin.name,
        ok: true,
        value: await plugin.run(input),
      });
    } catch (error) {
      results.push({
        name: plugin.name,
        ok: false,
        error: error instanceof Error ? error.message : "unknown error",
      });
    }
  }
  return results;
}
