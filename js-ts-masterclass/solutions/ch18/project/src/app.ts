import express, {
  type ErrorRequestHandler,
  type Express,
  type Request,
  type Response,
} from "express";
import { z } from "zod";
import { AppError, isAppError } from "./errors.js";

const createPaymentSchema = z.object({
  amountMinor: z.string().regex(/^[1-9]\d*$/),
  currency: z.enum(["USD", "EUR"]),
  recipient: z.string().trim().min(3).max(80),
});
const listQuerySchema = z.object({
  limit: z.coerce.number().int().min(1).max(50).default(20),
});
type Payment = {
  readonly id: string;
  readonly amountMinor: string;
  readonly currency: "USD" | "EUR";
  readonly recipient: string;
};

export function createPaymentsApp(): Express {
  const app = express();
  const payments: Payment[] = [];
  const idempotency = new Map<string, Payment>();
  let nextId = 1;

  app.disable("x-powered-by");
  app.use(express.json({ limit: "16kb" }));
  app.use((request, _response, next) => {
    request.headers["x-request-id"] ??=
      "request-" + request.method.toLowerCase() + "-" + request.path;
    next();
  });
  app.get("/health", (_request, response) =>
    response.status(200).json({ status: "ok" }),
  );
  app.get("/v1/payments", (request, response, next) => {
    const parsed = listQuerySchema.safeParse(request.query);
    if (!parsed.success) {
      next(
        new AppError(
          "invalid_request",
          400,
          "limit must be an integer from 1 to 50",
        ),
      );
      return;
    }
    const body = { data: payments.slice(0, parsed.data.limit) };
    response.set("Cache-Control", "private, max-age=30");
    response.set("ETag", 'W/"payments-' + payments.length + '"');
    response.status(200).json(body);
  });
  app.post("/v1/payments", (request, response, next) => {
    const key = request.get("Idempotency-Key");
    if (!key) {
      next(
        new AppError(
          "missing_idempotency_key",
          400,
          "Idempotency-Key is required",
        ),
      );
      return;
    }
    const parsed = createPaymentSchema.safeParse(request.body as unknown);
    if (!parsed.success) {
      next(new AppError("invalid_request", 400, "payment body is invalid"));
      return;
    }
    const previous = idempotency.get(key);
    if (previous) {
      response.status(200).json({ data: previous, replayed: true });
      return;
    }
    const payment: Payment = { id: "pay-" + nextId, ...parsed.data };
    nextId += 1;
    payments.push(payment);
    idempotency.set(key, payment);
    response
      .status(201)
      .location("/v1/payments/" + payment.id)
      .json({ data: payment, replayed: false });
  });
  app.get("/v1/payments/failure", async () => {
    throw new AppError(
      "dependency_unavailable",
      503,
      "settlement provider unavailable",
    );
  });
  app.use((_request, _response, next) =>
    next(new AppError("not_found", 404, "route not found")),
  );
  const errorHandler: ErrorRequestHandler = (
    error,
    _request: Request,
    response: Response,
    next,
  ) => {
    const appError = isAppError(error)
      ? error
      : new AppError("internal_error", 500, "unexpected error");
    void next;
    response
      .status(appError.status)
      .json({ error: appError.code, message: appError.message });
  };
  app.use(errorHandler);
  return app;
}
