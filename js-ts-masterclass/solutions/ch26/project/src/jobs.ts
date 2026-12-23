import { Inject, Injectable } from "@nestjs/common";

export type Job = Readonly<{ id: string; type: string; payload: unknown }>;

export interface JobQueue {
  enqueue(job: Job): Promise<void>;
  takeNext(): Promise<Job | undefined>;
}

export const JOB_QUEUE = Symbol("JOB_QUEUE");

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
  private accepting = true;
  private readonly active = new Set<Promise<void>>();
  private stopPromise: Promise<void> | undefined;

  public constructor(@Inject(JOB_QUEUE) private readonly queue: JobQueue) {}

  public async requestRun(tenantId: string, date: string): Promise<void> {
    if (!this.accepting) throw new Error("Worker is stopping");
    await this.queue.enqueue({
      id: "reconcile:" + tenantId + ":" + date,
      type: "reconcile",
      payload: { tenantId, date },
    });
  }

  public execute(
    job: Job,
    handler: (job: Job) => Promise<void>,
  ): Promise<void> {
    if (!this.accepting) return Promise.reject(new Error("Worker is stopping"));
    const operation = handler(job);
    this.active.add(operation);
    // Use both handlers rather than ignoring finally()'s returned promise: finally
    // would create another rejected promise if the job fails.
    void operation.then(
      () => this.active.delete(operation),
      () => this.active.delete(operation),
    );
    return operation;
  }

  public stop(): Promise<void> {
    this.accepting = false;
    this.stopPromise ??= Promise.all([...this.active]).then(() => undefined);
    return this.stopPromise;
  }
}
