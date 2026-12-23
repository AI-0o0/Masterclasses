import type { CreateNote, NotesRepository, Page } from "./repository.js";

export class NotesService {
  public constructor(private readonly repository: NotesRepository) {}

  public create(input: CreateNote) {
    const title = input.title.trim();
    if (title.length === 0) throw new Error("title must not be blank");
    return this.repository.create({ ...input, title });
  }

  public list(tenantId: string, limit: number, cursor?: string): Promise<Page> {
    if (!Number.isInteger(limit) || limit < 1 || limit > 50)
      throw new Error("limit must be between 1 and 50");
    return this.repository.list(tenantId, limit, cursor);
  }
}
