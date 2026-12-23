import { EventEmitter } from "node:events";

const paymentEvents = new EventEmitter();
paymentEvents.on("settled", (paymentId) => console.log("settled", paymentId));
paymentEvents.emit("settled", "pay-42");
