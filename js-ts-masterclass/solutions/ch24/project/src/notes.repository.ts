export type Note = Readonly<{ id: string; tenantId: string; title: string }>;
export type CreateNote = Readonly<{ tenantId: string; title: string }>;

export interface NotesRepository {
  create(input: CreateNote): Promise<Note>;
  list(tenantId: string): Promise<readonly Note[]>;
}

export const NOTES_REPOSITORY = Symbol("NOTES_REPOSITORY");

export class MemoryNotesRepository implements NotesRepository {
  private readonly notes: Note[] = [];
  public async create(input: CreateNote): Promise<Note> {
    const note = { id: "note-" + (this.notes.length + 1), ...input };
    this.notes.push(note);
    return note;
  }
  public async list(tenantId: string): Promise<readonly Note[]> {
    return this.notes.filter((note) => note.tenantId === tenantId);
  }
}
