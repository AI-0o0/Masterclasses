import { Controller, Get, Inject } from "@nestjs/common";
import {
  HealthCheck,
  HealthCheckService,
  HealthIndicatorService,
} from "@nestjs/terminus";

export interface ReadinessProbe {
  database(): Promise<void>;
  broker(): Promise<void>;
}

export const READINESS_PROBE = Symbol("READINESS_PROBE");

/** No-op adapter for the self-contained sample; replace with real dependency probes. */
export class MemoryReadinessProbe implements ReadinessProbe {
  public async database(): Promise<void> {}
  public async broker(): Promise<void> {}
}

@Controller({ path: "health", version: "1" })
export class ReadinessController {
  public constructor(
    private readonly checks: HealthCheckService,
    private readonly indicator: HealthIndicatorService,
    @Inject(READINESS_PROBE) private readonly probes: ReadinessProbe,
  ) {}

  @Get("ready")
  @HealthCheck()
  public readiness() {
    return this.checks.check([
      () =>
        this.indicator
          .check("database")
          .attempt(() => this.probes.database())
          .withTimeout(500),
      () =>
        this.indicator
          .check("broker")
          .attempt(() => this.probes.broker())
          .withTimeout(500),
    ]);
  }
}
