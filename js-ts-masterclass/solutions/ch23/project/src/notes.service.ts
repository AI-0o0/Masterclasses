import { Injectable } from "@nestjs/common";

export type Note = Readonly<{ id: string; title: string }>;

@Injectable()
export class NotesService {
  private readonly notes: Note[] = [
    { id: "note-1", title: "Understand the request lifecycle" },
  ];

  public list(): readonly Note[] {
    return this.notes;
  }
}
