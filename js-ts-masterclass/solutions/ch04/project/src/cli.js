import { DiscountedItem, InventoryItem } from "./item.js";
import { applyPricingPolicy, fixedDiscount } from "./policies.js";

const item = new InventoryItem("sku-1", 1000, 3);
const subclass = new DiscountedItem("sku-1", 1000, 3, 500);
const composed = applyPricingPolicy(item, fixedDiscount(500));
console.log("subclass=" + subclass.totalMinor() + " composition=" + composed);
