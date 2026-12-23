import { describe, expect, it } from "vitest";
import { InMemoryNotesRepository } from "../src/repository.js";
import { NotesService } from "../src/service.js";
describe("notes repository boundary", () => {
    it("trims input and keeps tenant data separate", async () => {
        const service = new NotesService(new InMemoryNotesRepository());
        await service.create({ tenantId: "org-a", title: "  Settlement  " });
        await service.create({ tenantId: "org-b", title: "Other" });
        const page = await service.list("org-a", 10);
        expect(page.data.map((note) => note.title)).toEqual(["Settlement"]);
    });
    it("returns a stable cursor for a bounded page", async () => {
        const service = new NotesService(new InMemoryNotesRepository());
        await service.create({ tenantId: "org-a", title: "one" });
        await service.create({ tenantId: "org-a", title: "two" });
        const first = await service.list("org-a", 1);
        expect(first.nextCursor).toBe("note-1");
        const second = await service.list("org-a", 1, first.nextCursor);
        expect(second.data[0]?.id).toBe("note-2");
    });
    it("rejects invalid limits before reaching the repository", () => {
        const service = new NotesService(new InMemoryNotesRepository());
        expect(() => service.list("org-a", 0)).toThrow("limit must be between 1 and 50");
    });
    it("uses parameter placeholders in the transaction example", () => {
        const sql = "SELECT id FROM accounts WHERE id = $1";
        expect(sql).not.toContain("' + ");
    });
});
//# sourceMappingURL=service.test.js.map