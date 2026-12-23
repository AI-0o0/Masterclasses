import { Module } from "@nestjs/common";
import { EventEmitterModule } from "@nestjs/event-emitter";
import { ScheduleModule } from "@nestjs/schedule";
import { TerminusModule } from "@nestjs/terminus";
import { LocalEventPublisher, MemoryBroker } from "./messaging.js";
import { TransferListener } from "./listener.js";
import { JOB_QUEUE, MemoryJobQueue, ReconciliationWorker } from "./jobs.js";
import { DailyReconciliationSchedule } from "./scheduler.js";
import { HealthController, ReportController } from "./controllers.js";
import {
  MemoryReadinessProbe,
  READINESS_PROBE,
  ReadinessController,
} from "./health.js";
import { RequestPolicyModule } from "./request-policy.module.js";

@Module({
  imports: [
    EventEmitterModule.forRoot(),
    ScheduleModule.forRoot(),
    TerminusModule,
    RequestPolicyModule,
  ],
  controllers: [ReportController, HealthController, ReadinessController],
  providers: [
    LocalEventPublisher,
    TransferListener,
    MemoryBroker,
    MemoryJobQueue,
    { provide: JOB_QUEUE, useExisting: MemoryJobQueue },
    ReconciliationWorker,
    DailyReconciliationSchedule,
    MemoryReadinessProbe,
    { provide: READINESS_PROBE, useExisting: MemoryReadinessProbe },
  ],
  exports: [
    LocalEventPublisher,
    TransferListener,
    MemoryBroker,
    MemoryJobQueue,
    ReconciliationWorker,
  ],
})
export class AppModule {}
