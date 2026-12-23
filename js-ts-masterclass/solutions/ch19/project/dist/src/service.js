export class NotesService {
    repository;
    constructor(repository) {
        this.repository = repository;
    }
    create(input) {
        const title = input.title.trim();
        if (title.length === 0)
            throw new Error("title must not be blank");
        return this.repository.create({ ...input, title });
    }
    list(tenantId, limit, cursor) {
        if (!Number.isInteger(limit) || limit < 1 || limit > 50)
            throw new Error("limit must be between 1 and 50");
        return this.repository.list(tenantId, limit, cursor);
    }
}
//# sourceMappingURL=service.js.map