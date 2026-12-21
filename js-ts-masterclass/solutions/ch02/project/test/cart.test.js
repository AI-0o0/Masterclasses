import test from "node:test";
import assert from "node:assert/strict";
import { createCart, priceItems } from "../src/cart.js";

test("cart stores exact minor-unit totals", () => {
  const cart = createCart();
  cart.add({ name: "Notebook", unitPriceMinor: 450, quantity: 2 });
  cart.add({ name: "Pen", unitPriceMinor: 125, quantity: 3 });
  assert.equal(cart.totalMinor(), 1275);
});

test("snapshots do not expose internal item records", () => {
  const cart = createCart();
  cart.add({ name: "Notebook", unitPriceMinor: 450, quantity: 2 });
  const copy = cart.snapshot();
  copy[0].quantity = 50;
  assert.equal(cart.totalMinor(), 900);
});

test("invalid item values are rejected", () => {
  assert.throws(
    () => priceItems([{ name: "bad", unitPriceMinor: 1.2, quantity: 1 }]),
    RangeError,
  );
  assert.throws(
    () => priceItems([{ name: "bad", unitPriceMinor: 100, quantity: 0 }]),
    RangeError,
  );
});
