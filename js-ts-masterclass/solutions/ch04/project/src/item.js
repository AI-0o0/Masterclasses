export class InventoryItem {
  #quantity;

  constructor(id, priceMinor, quantity) {
    if (typeof id !== "string" || id.length === 0)
      throw new TypeError("id is required");
    if (!Number.isSafeInteger(priceMinor) || priceMinor < 0)
      throw new RangeError("priceMinor must be nonnegative");
    this.id = id;
    this.priceMinor = priceMinor;
    this.#quantity = 0;
    this.quantity = quantity;
  }

  get quantity() {
    return this.#quantity;
  }

  set quantity(value) {
    if (!Number.isSafeInteger(value) || value < 0)
      throw new RangeError("quantity must be a nonnegative safe integer");
    this.#quantity = value;
  }

  totalMinor() {
    const total = this.priceMinor * this.#quantity;
    if (!Number.isSafeInteger(total))
      throw new RangeError("total exceeds safe integer range");
    return total;
  }
}

export class DiscountedItem extends InventoryItem {
  constructor(id, priceMinor, quantity, discountBasisPoints) {
    super(id, priceMinor, quantity);
    if (
      !Number.isSafeInteger(discountBasisPoints) ||
      discountBasisPoints < 0 ||
      discountBasisPoints > 10000
    ) {
      throw new RangeError("discount basis points must be between 0 and 10000");
    }
    this.discountBasisPoints = discountBasisPoints;
  }

  totalMinor() {
    return Math.floor(
      (super.totalMinor() * (10000 - this.discountBasisPoints)) / 10000,
    );
  }
}
