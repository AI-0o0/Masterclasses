import { Controller, Get } from "@nestjs/common";
import { NotesService } from "./notes.service.js";

@Controller("notes")
export class NotesController {
  public constructor(private readonly notes: NotesService) {}

  @Get()
  public list() {
    return { data: this.notes.list() };
  }
}
