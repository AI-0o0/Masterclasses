import { describe, expect, it } from "vitest";
import request from "supertest";
import { createApp } from "../src/app.js";
import { MemoryOutbox, MemoryTransferRepository } from "../src/domain.js";
function fixture() {
    const repository = new MemoryTransferRepository();
    const outbox = new MemoryOutbox();
    return { app: createApp(repository, outbox), outbox };
}
describe("hexagonal transfer service", () => {
    it("rejects a missing idempotency key", async () => {
        await request(fixture().app)
            .post("/v1/transfers")
            .send({ amountMinor: "10" })
            .expect(400, { error: "missing_idempotency_key" });
    });
    it("writes a transfer and an outbox event through ports", async () => {
        const { app, outbox } = fixture();
        const response = await request(app)
            .post("/v1/transfers")
            .set("Idempotency-Key", "k1")
            .send({ amountMinor: "10" })
            .expect(201);
        expect(response.body).toEqual({
            id: "transfer-1",
            amountMinor: "10",
            replayed: false,
        });
        expect(outbox.events).toHaveLength(1);
    });
    it("replays a key without a second outbox event", async () => {
        const { app, outbox } = fixture();
        await request(app)
            .post("/v1/transfers")
            .set("Idempotency-Key", "k1")
            .send({ amountMinor: "10" })
            .expect(201);
        await request(app)
            .post("/v1/transfers")
            .set("Idempotency-Key", "k1")
            .send({ amountMinor: "10" })
            .expect(200, { id: "transfer-1", amountMinor: "10", replayed: true });
        expect(outbox.events).toHaveLength(1);
    });
    it("keeps bigint amounts as strings at the HTTP boundary", async () => {
        const response = await request(fixture().app)
            .post("/v1/transfers")
            .set("Idempotency-Key", "k1")
            .send({ amountMinor: "9007199254740993" })
            .expect(201);
        expect(response.body.amountMinor).toBe("9007199254740993");
    });
});
//# sourceMappingURL=app.test.js.map