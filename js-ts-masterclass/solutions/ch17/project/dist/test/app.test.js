import { describe, expect, it } from "vitest";
import request from "supertest";
import { createNotesApp } from "../src/app.js";
describe("notes HTTP API", () => {
    it("returns a health response", async () => {
        await request(createNotesApp())
            .get("/health")
            .expect(200, { status: "ok" });
    });
    it("creates a note with a Location header and lists it", async () => {
        const app = createNotesApp();
        const created = await request(app)
            .post("/v1/notes")
            .send({ title: "Settlement review" })
            .expect(201);
        expect(created.headers.location).toBe("/v1/notes/note-1");
        expect(created.body.data).toEqual({
            id: "note-1",
            title: "Settlement review",
        });
        await request(app)
            .get("/v1/notes")
            .expect(200, {
            data: [{ id: "note-1", title: "Settlement review" }],
        });
    });
    it("rejects a blank title", async () => {
        await request(createNotesApp())
            .post("/v1/notes")
            .send({ title: "   " })
            .expect(400);
    });
});
//# sourceMappingURL=app.test.js.map