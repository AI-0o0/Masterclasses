import { NotesService } from "./notes.service.js";
export declare class NotesController {
    private readonly notes;
    constructor(notes: NotesService);
    list(): {
        data: readonly Readonly<{
            id: string;
            title: string;
        }>[];
    };
}
