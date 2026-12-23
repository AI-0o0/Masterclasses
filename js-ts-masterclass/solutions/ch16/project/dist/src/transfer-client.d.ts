export interface TransferResponse {
    readonly transferId: string;
    readonly amountMinor: string;
    readonly currency: "USD" | "EUR";
}
export declare function fetchTransfer(fetcher: typeof fetch, url: URL): Promise<TransferResponse>;
