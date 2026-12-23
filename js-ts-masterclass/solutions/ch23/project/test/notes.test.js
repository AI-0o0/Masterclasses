/* global describe, test, expect */
import { Test } from "@nestjs/testing";
import { AppModule } from "../dist/app.module.js";
import { NotesService } from "../dist/notes.service.js";

describe("Nest foundations", () => {
  test("resolves a provider from a testing module", async () => {
    const module = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();
    const service = module.get(NotesService);
    expect(service.list()).toEqual([
      { id: "note-1", title: "Understand the request lifecycle" },
    ]);
    await module.close();
  });
});
