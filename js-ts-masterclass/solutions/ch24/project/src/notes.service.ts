import { Inject, Injectable } from "@nestjs/common";
import { NOTES_REPOSITORY, type NotesRepository } from "./notes.repository.js";

@Injectable()
export class NotesService {
  public constructor(
    @Inject(NOTES_REPOSITORY) private readonly repository: NotesRepository,
  ) {}

  public create(tenantId: string, title: string) {
    return this.repository.create({ tenantId, title });
  }

  public list(tenantId: string) {
    return this.repository.list(tenantId);
  }
}
