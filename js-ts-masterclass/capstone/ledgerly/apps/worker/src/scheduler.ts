import { Injectable } from "@nestjs/common";
import { Cron, CronExpression } from "@nestjs/schedule";
import { ReconciliationService } from "./reconciliation.service.js";

@Injectable()
export class ReconciliationSchedule {
  public constructor(private readonly reconciliation: ReconciliationService) {}

  @Cron(CronExpression.EVERY_DAY_AT_MIDNIGHT, {
    timeZone: "UTC",
    waitForCompletion: true,
  })
  public async runDaily(): Promise<void> {
    await this.reconciliation.runDaily(new Date().toISOString().slice(0, 10));
  }
}
