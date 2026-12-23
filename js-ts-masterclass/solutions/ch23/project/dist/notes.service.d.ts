export type Note = Readonly<{
    id: string;
    title: string;
}>;
export declare class NotesService {
    private readonly notes;
    list(): readonly Note[];
}
