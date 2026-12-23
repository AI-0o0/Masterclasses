import { Module } from "@nestjs/common";
import { EventEmitterModule } from "@nestjs/event-emitter";
import { ScheduleModule } from "@nestjs/schedule";
import { LocalEventPublisher, MemoryBroker } from "./messaging.js";
import { TransferListener } from "./listener.js";
import { MemoryJobQueue, ReconciliationWorker } from "./jobs.js";
import { DailyReconciliationSchedule } from "./scheduler.js";

@Module({
  imports: [EventEmitterModule.forRoot(), ScheduleModule.forRoot()],
  providers: [
    LocalEventPublisher,
    TransferListener,
    MemoryBroker,
    MemoryJobQueue,
    ReconciliationWorker,
    DailyReconciliationSchedule,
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
