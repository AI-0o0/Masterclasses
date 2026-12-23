import express, { type Express, type Request, type Response } from "express";
import { z } from "zod";

const createNoteSchema = z.object({ title: z.string().trim().min(1).max(120) });
type Note = { readonly id: string; readonly title: string };

export function createNotesApp(): Express {
  const app = express();
  const notes: Note[] = [];
  let nextId = 1;
  app.use(express.json({ limit: "16kb" }));
  app.get("/health", (_request, response) =>
    response.status(200).json({ status: "ok" }),
  );
  app.get("/v1/notes", (_request, response) =>
    response.status(200).json({ data: notes }),
  );
  app.post("/v1/notes", (request: Request, response: Response) => {
    const parsed = createNoteSchema.safeParse(request.body as unknown);
    if (!parsed.success) {
      response.status(400).json({ error: "invalid_request" });
      return;
    }
    const note: Note = { id: "note-" + nextId, title: parsed.data.title };
    nextId += 1;
    notes.push(note);
    response
      .status(201)
      .location("/v1/notes/" + note.id)
      .json({ data: note });
  });
  return app;
}
