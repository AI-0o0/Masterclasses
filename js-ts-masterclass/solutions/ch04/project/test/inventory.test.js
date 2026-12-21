import test from "node:test";
import assert from "node:assert/strict";
import { DiscountedItem, InventoryItem } from "../src/item.js";
import { applyPricingPolicy, fixedDiscount } from "../src/policies.js";

test("base and composed pricing preserve integer minor units", () => {
  const item = new InventoryItem("sku-1", 1000, 3);
  assert.equal(item.totalMinor(), 3000);
  assert.equal(applyPricingPolicy(item, fixedDiscount(500)), 2850);
});

test("inheritance applies the same discount", () => {
  assert.equal(new DiscountedItem("sku-1", 1000, 3, 500).totalMinor(), 2850);
});

test("invalid quantities are rejected", () => {
  assert.throws(() => new InventoryItem("sku-1", 100, -1), RangeError);
});
