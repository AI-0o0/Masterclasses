export class InMemoryNotesRepository {
    notes = [];
    nextId = 1;
    clock = 1;
    async create(input) {
        const note = {
            id: "note-" + this.nextId,
            tenantId: input.tenantId,
            title: input.title,
            createdAt: this.clock,
        };
        this.nextId += 1;
        this.clock += 1;
        this.notes.push(note);
        return note;
    }
    async list(tenantId, limit, cursor) {
        const start = cursor
            ? this.notes.findIndex((note) => note.id === cursor) + 1
            : 0;
        const filtered = this.notes
            .filter((note) => note.tenantId === tenantId)
            .slice(start, start + limit);
        const last = filtered.at(-1);
        return last && start + filtered.length < this.notes.length
            ? { data: filtered, nextCursor: last.id }
            : { data: filtered };
    }
}
//# sourceMappingURL=repository.js.map