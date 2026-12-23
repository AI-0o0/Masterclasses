export async function fetchTransfer(fetcher, url) {
    const response = await fetcher(url);
    if (!response.ok)
        throw new Error("Transfer request failed with status " + response.status);
    const raw = await response.json();
    if (raw === null || typeof raw !== "object")
        throw new Error("Invalid transfer response");
    if (!("transferId" in raw) ||
        typeof raw.transferId !== "string" ||
        !("amountMinor" in raw) ||
        typeof raw.amountMinor !== "string" ||
        !("currency" in raw) ||
        (raw.currency !== "USD" && raw.currency !== "EUR")) {
        throw new Error("Invalid transfer response");
    }
    return {
        transferId: raw.transferId,
        amountMinor: raw.amountMinor,
        currency: raw.currency,
    };
}
//# sourceMappingURL=transfer-client.js.map