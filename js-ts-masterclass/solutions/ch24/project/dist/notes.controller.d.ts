import { CreateNoteDto } from "./notes.dto.js";
import { NotesService } from "./notes.service.js";
export declare class NotesController {
    private readonly notes;
    constructor(notes: NotesService);
    list(): Promise<{
        data: readonly Readonly<{
            id: string;
            tenantId: string;
            title: string;
        }>[];
    }>;
    create(body: CreateNoteDto): Promise<{
        data: Readonly<{
            id: string;
            tenantId: string;
            title: string;
        }>;
    }>;
}
