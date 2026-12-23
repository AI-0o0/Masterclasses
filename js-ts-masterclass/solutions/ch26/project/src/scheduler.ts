import { Injectable } from "@nestjs/common";
import { Cron, CronExpression } from "@nestjs/schedule";
import { ReconciliationWorker } from "./jobs.js";

@Injectable()
export class DailyReconciliationSchedule {
  public constructor(private readonly worker: ReconciliationWorker) {}

  @Cron(CronExpression.EVERY_DAY_AT_MIDNIGHT)
  public async run(): Promise<void> {
    await this.worker.requestRun(
      "scheduled-tenant",
      new Date().toISOString().slice(0, 10),
    );
  }
}
