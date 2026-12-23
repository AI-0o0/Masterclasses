function assertNever(value) {
    throw new Error("Unexpected payment state: " + JSON.stringify(value));
}
export function describePayment(payment) {
    switch (payment.status) {
        case "pending":
            return "waiting " + payment.paymentId;
        case "posted":
            return "sequence " + payment.ledgerSequence;
        case "rejected":
            return "reason " + payment.reason;
        default:
            return assertNever(payment);
    }
}
export function parsePayment(value) {
    if (value === null || typeof value !== "object")
        return undefined;
    if (!("status" in value) || !("paymentId" in value))
        return undefined;
    if (typeof value.status !== "string" || typeof value.paymentId !== "string")
        return undefined;
    if (value.status === "pending")
        return { status: "pending", paymentId: value.paymentId };
    if (value.status === "posted" &&
        "ledgerSequence" in value &&
        typeof value.ledgerSequence === "number") {
        return {
            status: "posted",
            paymentId: value.paymentId,
            ledgerSequence: value.ledgerSequence,
        };
    }
    if (value.status === "rejected" &&
        "reason" in value &&
        typeof value.reason === "string") {
        return {
            status: "rejected",
            paymentId: value.paymentId,
            reason: value.reason,
        };
    }
    return undefined;
}
//# sourceMappingURL=payment.js.map