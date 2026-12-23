type Payment =
  | { status: "pending"; paymentId: string }
  | { status: "posted"; paymentId: string; ledgerSequence: number }
  | { status: "rejected"; paymentId: string; reason: string };

function describe(payment: Payment): string {
  switch (payment.status) {
    case "pending":
      return "waiting " + payment.paymentId;
    case "posted":
      return "sequence " + payment.ledgerSequence;
    case "rejected":
      return "reason " + payment.reason;
  }
}

console.log(
  describe({ status: "posted", paymentId: "pay-11", ledgerSequence: 8 }),
);
