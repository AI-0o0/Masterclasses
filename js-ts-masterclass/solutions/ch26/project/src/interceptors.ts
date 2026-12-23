import {
  Inject,
  Injectable,
  Logger,
  type CallHandler,
  type ExecutionContext,
  type NestInterceptor,
} from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import { Observable, finalize, from, mergeMap, of, tap, timeout } from "rxjs";
import { CACHE_PORT, CACHE_TTL_METADATA, type CachePort } from "./cache.js";

@Injectable()
export class LoggingInterceptor implements NestInterceptor {
  private readonly logger = new Logger(LoggingInterceptor.name);

  public intercept(
    context: ExecutionContext,
    next: CallHandler,
  ): Observable<unknown> {
    const request = context.switchToHttp().getRequest<{
      method?: string;
      route?: { path?: string };
      id?: string;
    }>();
    const startedAt = Date.now();
    let outcome: "success" | "error" | "cancelled" = "cancelled";
    return next.handle().pipe(
      tap({
        next: () => {
          outcome = "success";
        },
        error: () => {
          outcome = "error";
        },
      }),
      finalize(() => {
        this.logger.log(
          JSON.stringify({
            event: "http.request.complete",
            method: request.method ?? "?",
            route: request.route?.path ?? "unmatched",
            requestId: request.id ?? "missing",
            outcome,
            durationMs: Date.now() - startedAt,
          }),
        );
      }),
    );
  }
}

@Injectable()
export class TimeoutInterceptor implements NestInterceptor {
  private readonly timeoutMs = 2_000;

  public intercept(
    _context: ExecutionContext,
    next: CallHandler,
  ): Observable<unknown> {
    return next.handle().pipe(timeout({ each: this.timeoutMs }));
  }
}

@Injectable()
export class CacheInterceptor implements NestInterceptor {
  public constructor(
    private readonly reflector: Reflector,
    @Inject(CACHE_PORT) private readonly cache: CachePort,
  ) {}

  public intercept(
    context: ExecutionContext,
    next: CallHandler,
  ): Observable<unknown> {
    const ttlMs = this.reflector.get<number>(
      CACHE_TTL_METADATA,
      context.getHandler(),
    );
    if (ttlMs === undefined || context.getType() !== "http")
      return next.handle();

    const request = context.switchToHttp().getRequest<{
      method?: string;
      originalUrl?: string;
      url?: string;
      headers?: Record<string, string | string[] | undefined>;
      user?: { tenantId?: string };
    }>();
    const method = request.method ?? "GET";
    // This demo only caches reads. Including tenant and representation inputs avoids
    // accidentally sharing authenticated responses across principals or variants.
    if (method !== "GET" && method !== "HEAD") return next.handle();
    const tenantId = request.user?.tenantId;
    // No verified identity means no private-response cache access. Public caching
    // should be a separate explicit policy rather than a shared fallback key.
    if (tenantId === undefined) return next.handle();
    const accept = request.headers?.accept ?? "";
    const key = `${tenantId}:${method}:${request.originalUrl ?? request.url ?? ""}:${accept}`;

    return from(this.cache.get(key)).pipe(
      mergeMap((cached) => {
        if (cached !== undefined) return of(cached);
        return next
          .handle()
          .pipe(
            mergeMap((value) =>
              from(this.cache.set(key, value, ttlMs)).pipe(
                mergeMap(() => of(value)),
              ),
            ),
          );
      }),
    );
  }
}
