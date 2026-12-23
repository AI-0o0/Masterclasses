export type Job = Readonly<{
    id: string;
    type: string;
    payload: unknown;
}>;
export interface JobQueue {
    enqueue(job: Job): Promise<void>;
    takeNext(): Promise<Job | undefined>;
}
export declare class MemoryJobQueue implements JobQueue {
    private readonly jobs;
    enqueue(job: Job): Promise<void>;
    takeNext(): Promise<Job | undefined>;
}
export declare class ReconciliationWorker {
    private readonly queue;
    constructor(queue: MemoryJobQueue);
    requestRun(tenantId: string, date: string): Promise<void>;
}
