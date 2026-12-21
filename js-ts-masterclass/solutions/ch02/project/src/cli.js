import { createCart } from "./cart.js";

const cart = createCart();
cart.add({ name: "Notebook", unitPriceMinor: 450, quantity: 2 });
cart.add({ name: "Pen", unitPriceMinor: 125, quantity: 3 });
console.log("totalMinor=" + cart.totalMinor());
