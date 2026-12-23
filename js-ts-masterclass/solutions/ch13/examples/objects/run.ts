interface PaymentView {
  readonly paymentId: string;
  readonly amount?: number;
}

const stored = { paymentId: "pay-13", internalNote: "manual review" };
const view: PaymentView = stored;
const draft = { paymentId: "pay-14", amount: 125 } satisfies PaymentView;

console.log(view.paymentId, draft.amount ?? 0);
