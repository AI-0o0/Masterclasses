import express, { type Express } from "express";
import { z } from "zod";
import {
  TransferService,
  type Outbox,
  type TransferRepository,
} from "./domain.js";

const schema = z.object({ amountMinor: z.string().regex(/^[1-9]\d*$/) });

export function createApp(
  repository: TransferRepository,
  outbox: Outbox,
): Express {
  const service = new TransferService(repository, outbox);
  const app = express();
  app.use(express.json());
  app.post("/v1/transfers", async (request, response, next) => {
    try {
      const key = request.get("Idempotency-Key");
      if (!key)
        return response.status(400).json({ error: "missing_idempotency_key" });
      const parsed = schema.safeParse(request.body as unknown);
      if (!parsed.success)
        return response.status(400).json({ error: "invalid_request" });
      const result = await service.execute({
        tenantId: "tenant-a",
        idempotencyKey: key,
        amountMinor: BigInt(parsed.data.amountMinor),
      });
      return response.status(result.replayed ? 200 : 201).json({
        id: result.transfer.id,
        amountMinor: result.transfer.amountMinor.toString(),
        replayed: result.replayed,
      });
    } catch (error) {
      next(error);
    }
  });
  app.use(
    (
      error: unknown,
      _request: express.Request,
      response: express.Response,
      next: express.NextFunction,
    ) => {
      void next;
      response.status(500).json({
        error: error instanceof Error ? error.message : "internal_error",
      });
    },
  );
  return app;
}
