export type Note = Readonly<{
  id: string;
  tenantId: string;
  title: string;
  createdAt: number;
}>;

export type CreateNote = Readonly<{ tenantId: string; title: string }>;
export type Page = Readonly<{ data: readonly Note[]; nextCursor?: string }>;

export interface NotesRepository {
  create(input: CreateNote): Promise<Note>;
  list(tenantId: string, limit: number, cursor?: string): Promise<Page>;
}

export class InMemoryNotesRepository implements NotesRepository {
  private readonly notes: Note[] = [];
  private nextId = 1;
  private clock = 1;

  public async create(input: CreateNote): Promise<Note> {
    const note: Note = {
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

  public async list(
    tenantId: string,
    limit: number,
    cursor?: string,
  ): Promise<Page> {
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
