interface PaymentReceipt {
  readonly receipt: string;
}

type ReceiptId = PaymentReceipt["receipt"];
const receipt: PaymentReceipt = { receipt: "pay-7" };
console.log(receipt.receipt, typeof receipt.receipt satisfies ReceiptId);
