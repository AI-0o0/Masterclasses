import { Controller, Get, UseInterceptors } from "@nestjs/common";
import { Cacheable } from "./cache.js";
import { CacheInterceptor } from "./interceptors.js";

@Controller({ path: "reports", version: "1" })
@UseInterceptors(CacheInterceptor)
export class ReportController {
  private generated = 0;

  @Get("summary")
  @Cacheable(1_000)
  public summary(): Readonly<{ generated: number; totalMinor: string }> {
    this.generated += 1;
    return { generated: this.generated, totalMinor: "2500" };
  }
}

@Controller({ path: "health", version: "1" })
export class HealthController {
  @Get("live")
  public live(): Readonly<{ status: "ok" }> {
    return { status: "ok" };
  }
}
