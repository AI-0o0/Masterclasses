export const NOTES_REPOSITORY = Symbol("NOTES_REPOSITORY");
export class MemoryNotesRepository {
    notes = [];
    async create(input) {
        const note = { id: "note-" + (this.notes.length + 1), ...input };
        this.notes.push(note);
        return note;
    }
    async list(tenantId) {
        return this.notes.filter((note) => note.tenantId === tenantId);
    }
}
//# sourceMappingURL=notes.repository.js.map