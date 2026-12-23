import { type NotesRepository } from "./notes.repository.js";
export declare class NotesService {
    private readonly repository;
    constructor(repository: NotesRepository);
    create(tenantId: string, title: string): Promise<Readonly<{
        id: string;
        tenantId: string;
        title: string;
    }>>;
    list(tenantId: string): Promise<readonly Readonly<{
        id: string;
        tenantId: string;
        title: string;
    }>[]>;
}
