import { Injectable } from "@nestjs/common";

export type Job = Readonly<{ id: string; type: string; payload: unknown }>;

export interface JobQueue {
  enqueue(job: Job): Promise<void>;
  takeNext(): Promise<Job | undefined>;
}

@Injectable()
export class MemoryJobQueue implements JobQueue {
  private readonly jobs: Job[] = [];
  public async enqueue(job: Job): Promise<void> {
    if (!this.jobs.some((stored) => stored.id === job.id)) this.jobs.push(job);
  }
  public async takeNext(): Promise<Job | undefined> {
    return this.jobs.shift();
  }
}

@Injectable()
export class ReconciliationWorker {
  public constructor(private readonly queue: MemoryJobQueue) {}
  public async requestRun(tenantId: string, date: string): Promise<void> {
    await this.queue.enqueue({
      id: "reconcile:" + tenantId + ":" + date,
      type: "reconcile",
      payload: { tenantId, date },
    });
  }
}
