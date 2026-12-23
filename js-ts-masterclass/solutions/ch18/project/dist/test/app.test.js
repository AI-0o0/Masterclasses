import { describe, expect, it } from "vitest";
import request from "supertest";
import { createPaymentsApp } from "../src/app.js";
describe("Express payment service", () => {
    it("validates the idempotency header", async () => {
        const response = await request(createPaymentsApp())
            .post("/v1/payments")
            .send({ amountMinor: "1250", currency: "USD", recipient: "Amina" });
        expect(response.status).toBe(400);
        expect(response.body.error).toBe("missing_idempotency_key");
    });
    it("replays a payment for the same idempotency key", async () => {
        const app = createPaymentsApp();
        const payload = {
            amountMinor: "1250",
            currency: "USD",
            recipient: "Amina",
        };
        const first = await request(app)
            .post("/v1/payments")
            .set("Idempotency-Key", "settlement-1")
            .send(payload)
            .expect(201);
        const second = await request(app)
            .post("/v1/payments")
            .set("Idempotency-Key", "settlement-1")
            .send(payload)
            .expect(200);
        expect(first.body.data).toEqual({ id: "pay-1", ...payload });
        expect(second.body).toEqual({ data: first.body.data, replayed: true });
    });
    it("lets Express 5 route rejected promises to error middleware", async () => {
        await request(createPaymentsApp()).get("/v1/payments/failure").expect(503, {
            error: "dependency_unavailable",
            message: "settlement provider unavailable",
        });
    });
    it("sets cache metadata on a collection response", async () => {
        const response = await request(createPaymentsApp())
            .get("/v1/payments")
            .expect(200);
        expect(response.headers["cache-control"]).toBe("private, max-age=30");
        expect(response.headers.etag).toBe('W/"payments-0"');
    });
});
//# sourceMappingURL=app.test.js.map