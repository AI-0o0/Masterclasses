import { randomUUID } from "node:crypto";
import type { INestApplication } from "@nestjs/common";
import { DocumentBuilder, SwaggerModule } from "@nestjs/swagger";
import { trace } from "@opentelemetry/api";
import { json, type Request, type Response, type NextFunction } from "express";
import { logger, runWithRequestContext } from "@ledgerly/platform";

export function configure(app: INestApplication) {
  const buckets = new Map<string, number>();
  let minute = 0;
  app.use((req: Request, res: Response, next: NextFunction) => {
    const requestId = randomUUID();
    res.setHeader("x-request-id", requestId);
    res.setHeader("cache-control", "no-store");
    runWithRequestContext({ requestId }, () =>
      trace.getTracer("ledgerly").startActiveSpan("http.request", (span) => {
        const start = performance.now();
        res.once("close", () => {
          const status = res.writableFinished ? res.statusCode : 499;
          span.setAttribute("http.response.status_code", status);
          span.end();
          if (req.path.startsWith("/v1/"))
            logger.info(
              {
                requestId,
                status,
                method: req.method,
                durationMs: performance.now() - start,
                traceId: span.spanContext().traceId,
              },
              "http",
            );
        });
        if (req.path.startsWith("/v1/")) {
          const window = Math.floor(Date.now() / 60000);
          if (window !== minute) {
            minute = window;
            buckets.clear();
          }
          const auth = req.path.startsWith("/v1/auth/");
          const key = `${req.socket.remoteAddress}:${auth}`;
          const count = buckets.get(key) ?? 0;
          if (count >= (auth ? 30 : 300) || (!count && buckets.size >= 10000))
            return res.status(429).json({ error: "rate_limited" });
          buckets.set(key, count + 1);
        }
        next();
      }),
    );
  });
  app.use(json({ limit: "32kb" }));
  const config = new DocumentBuilder()
    .setTitle("Ledgerly API")
    .setVersion("1.0.0")
    .addBearerAuth()
    .build();
  const doc = SwaggerModule.createDocument(app, config);
  SwaggerModule.setup("docs", app, doc);
  return doc;
}
