import { ReconciliationWorker } from "./jobs.js";
export declare class DailyReconciliationSchedule {
    private readonly worker;
    constructor(worker: ReconciliationWorker);
    run(): Promise<void>;
}
