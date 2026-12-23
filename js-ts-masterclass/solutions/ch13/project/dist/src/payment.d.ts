export type Payment = {
    readonly status: "pending";
    readonly paymentId: string;
} | {
    readonly status: "posted";
    readonly paymentId: string;
    readonly ledgerSequence: number;
} | {
    readonly status: "rejected";
    readonly paymentId: string;
    readonly reason: string;
};
export declare function describePayment(payment: Payment): string;
export declare function parsePayment(value: unknown): Payment | undefined;
