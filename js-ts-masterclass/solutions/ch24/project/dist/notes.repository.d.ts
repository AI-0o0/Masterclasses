export type Note = Readonly<{
    id: string;
    tenantId: string;
    title: string;
}>;
export type CreateNote = Readonly<{
    tenantId: string;
    title: string;
}>;
export interface NotesRepository {
    create(input: CreateNote): Promise<Note>;
    list(tenantId: string): Promise<readonly Note[]>;
}
export declare const NOTES_REPOSITORY: unique symbol;
export declare class MemoryNotesRepository implements NotesRepository {
    private readonly notes;
    create(input: CreateNote): Promise<Note>;
    list(tenantId: string): Promise<readonly Note[]>;
}
