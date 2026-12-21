export function priceItems(items) {
  return items.reduce((total, item) => {
    validateItem(item);
    return total + item.unitPriceMinor * item.quantity;
  }, 0);
}

export function createCart() {
  const items = [];
  return Object.freeze({
    add(item) {
      validateItem(item);
      items.push({ ...item });
    },
    snapshot() {
      return items.map((item) => ({ ...item }));
    },
    totalMinor() {
      return priceItems(items);
    },
  });
}

function validateItem(item) {
  if (typeof item.name !== "string" || item.name.length === 0) {
    throw new TypeError("Item name is required");
  }
  if (!Number.isSafeInteger(item.unitPriceMinor) || item.unitPriceMinor < 0) {
    throw new RangeError("Unit price must be nonnegative integer minor units");
  }
  if (!Number.isSafeInteger(item.quantity) || item.quantity < 1) {
    throw new RangeError("Quantity must be a positive safe integer");
  }
}
