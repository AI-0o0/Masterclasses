import { Body, Controller, Get, Post } from "@nestjs/common";
import { CreateNoteDto } from "./notes.dto.js";
import { NotesService } from "./notes.service.js";

@Controller("v1/notes")
export class NotesController {
  public constructor(private readonly notes: NotesService) {}

  @Get()
  public async list() {
    return { data: await this.notes.list("tenant-demo") };
  }

  @Post()
  public async create(@Body() body: CreateNoteDto) {
    const note = await this.notes.create("tenant-demo", body.title);
    return { data: note };
  }
}
