export declare function nearestRank(values: readonly number[], percentile: number): number;
export declare function observeEventLoop(intervalMilliseconds?: number): {
    read(): {
        p95Milliseconds: number;
        utilization: number;
    };
    stop(): void;
};
export declare function sumTo(limit: number): number;
