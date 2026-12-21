import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { supportsRuntime } from "../src/cli.js";

const cliPath = fileURLToPath(new URL("../src/cli.js", import.meta.url));

test("help prints usage", () => {
  const result = spawnSync(process.execPath, [cliPath, "--help"], {
    encoding: "utf8",
  });
  assert.equal(result.status, 0);
  assert.match(result.stdout, /^Usage: toolcheck/);
});

test("supported Node runtime passes the check", () => {
  const result = spawnSync(process.execPath, [cliPath, "--check"], {
    encoding: "utf8",
  });
  assert.equal(result.status, 0);
  assert.equal(result.stdout.trim(), "runtime=ok");
});

test("unknown option exits with usage error", () => {
  const result = spawnSync(process.execPath, [cliPath, "--unknown"], {
    encoding: "utf8",
  });
  assert.equal(result.status, 2);
  assert.match(result.stderr, /Unknown option/);
});

test("runtime version parsing rejects unsupported and malformed versions", () => {
  assert.equal(supportsRuntime("20.11.0"), false);
  assert.equal(supportsRuntime("26.15.1"), true);
  assert.equal(supportsRuntime("unknown"), false);
});
