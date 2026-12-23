import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const legacy = require("./legacy.cjs") as { readonly status: string };
console.log(legacy.status);
