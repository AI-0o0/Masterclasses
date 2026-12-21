import { buildTrace } from "../../project/src/trace.js";
for (const event of await buildTrace()) console.log(event);
