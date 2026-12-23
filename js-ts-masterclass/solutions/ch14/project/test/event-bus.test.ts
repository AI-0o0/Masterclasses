import { describe, expect, it } from "vitest";
import { EventBus } from "../src/event-bus.js";

type PaymentEvents = {
  "payment.posted": { paymentId: string; sequence: number };
  "payment.failed": { paymentId: string; reason: string };
};

describe("typed event bus", () => {
  it("delivers a matching payload and unsubscribes", () => {
    const bus = new EventBus<PaymentEvents>();
    const received: string[] = [];
    const unsubscribe = bus.on("payment.posted", (event) => {
      received.push(event.paymentId + ":" + event.sequence);
    });
    bus.emit("payment.posted", { paymentId: "pay-13", sequence: 8 });
    unsubscribe();
    bus.emit("payment.posted", { paymentId: "pay-14", sequence: 9 });
    expect(received).toEqual(["pay-13:8"]);
  });

  it("invokes multiple listeners in registration order", () => {
    const bus = new EventBus<PaymentEvents>();
    const received: string[] = [];
    bus.on("payment.failed", (event) => received.push("first:" + event.reason));
    bus.on("payment.failed", (event) =>
      received.push("second:" + event.reason),
    );

    bus.emit("payment.failed", { paymentId: "pay-15", reason: "expired" });

    expect(received).toEqual(["first:expired", "second:expired"]);
  });

  it("rejects mismatched event names and payloads at compile time", () => {
    const bus = new EventBus<PaymentEvents>();
    // @ts-expect-error payment.failed is not a valid payment.posted payload
    bus.emit("payment.posted", { paymentId: "pay-16", reason: "expired" });
    // @ts-expect-error payment.unknown is not in PaymentEvents
    bus.emit("payment.unknown", { paymentId: "pay-16" });
  });
});
