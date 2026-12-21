const addTax = (rate) => (subtotal) => subtotal + subtotal * rate;
const standardRate = addTax(0.08);
console.log(standardRate(100));
