import { describe, expect, it } from "vitest";
import { EventBus } from "../src/event-bus.js";
describe("typed event bus", () => {
    it("delivers a matching payload and unsubscribes", () => {
        const bus = new EventBus();
        const received = [];
        const unsubscribe = bus.on("payment.posted", (event) => {
            received.push(event.paymentId + ":" + event.sequence);
        });
        bus.emit("payment.posted", { paymentId: "pay-13", sequence: 8 });
        unsubscribe();
        bus.emit("payment.posted", { paymentId: "pay-14", sequence: 9 });
        expect(received).toEqual(["pay-13:8"]);
    });
});
//# sourceMappingURL=event-bus.test.js.map