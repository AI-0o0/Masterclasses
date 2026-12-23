export type Note = Readonly<{
    id: string;
    tenantId: string;
    title: string;
    createdAt: number;
}>;
export type CreateNote = Readonly<{
    tenantId: string;
    title: string;
}>;
export type Page = Readonly<{
    data: readonly Note[];
    nextCursor?: string;
}>;
export interface NotesRepository {
    create(input: CreateNote): Promise<Note>;
    list(tenantId: string, limit: number, cursor?: string): Promise<Page>;
}
export declare class InMemoryNotesRepository implements NotesRepository {
    private readonly notes;
    private nextId;
    private clock;
    create(input: CreateNote): Promise<Note>;
    list(tenantId: string, limit: number, cursor?: string): Promise<Page>;
}
