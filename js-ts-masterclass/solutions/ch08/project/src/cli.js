import { buildTrace } from "./trace.js";

for (const event of await buildTrace()) console.log(event);
