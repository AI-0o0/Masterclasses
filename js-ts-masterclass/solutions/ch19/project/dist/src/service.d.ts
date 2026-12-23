import type { CreateNote, NotesRepository, Page } from "./repository.js";
export declare class NotesService {
    private readonly repository;
    constructor(repository: NotesRepository);
    create(input: CreateNote): Promise<Readonly<{
        id: string;
        tenantId: string;
        title: string;
        createdAt: number;
    }>>;
    list(tenantId: string, limit: number, cursor?: string): Promise<Page>;
}
