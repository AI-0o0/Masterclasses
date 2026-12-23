import { EventEmitter, once } from "node:events";

const bus = new EventEmitter();
const log = (id) => console.log("received", id);
bus.on("posted", log);
const next = once(bus, "posted");
bus.emit("posted", "pay-7");
bus.off("posted", log);
console.log("listeners", bus.listenerCount("posted"));
const [id] = await next;
console.log("resumed", id);
