export function applyPricingPolicy(item, policy) {
  const subtotal = item.totalMinor();
  const total = policy(subtotal);
  if (!Number.isSafeInteger(total) || total < 0)
    throw new RangeError("policy returned invalid total");
  return total;
}

export function fixedDiscount(basisPoints) {
  if (
    !Number.isSafeInteger(basisPoints) ||
    basisPoints < 0 ||
    basisPoints > 10000
  ) {
    throw new RangeError("discount basis points must be between 0 and 10000");
  }
  return (subtotal) => Math.floor((subtotal * (10000 - basisPoints)) / 10000);
}
