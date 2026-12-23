import { Module } from "@nestjs/common";
import { ConfigModule } from "@nestjs/config";
import { validateEnvironment } from "./config.js";
import { NOTES_REPOSITORY, MemoryNotesRepository } from "./notes.repository.js";
import { NotesController } from "./notes.controller.js";
import { NotesService } from "./notes.service.js";

@Module({
  imports: [
    ConfigModule.forRoot({ isGlobal: true, validate: validateEnvironment }),
  ],
  controllers: [NotesController],
  providers: [
    NotesService,
    { provide: NOTES_REPOSITORY, useClass: MemoryNotesRepository },
  ],
})
export class AppModule {}
