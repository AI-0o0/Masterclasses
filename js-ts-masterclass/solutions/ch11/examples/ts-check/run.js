/** @param {number[]} cents */
function totalCents(cents) {
  return cents.reduce((total, amount) => total + amount, 0);
}

console.log(totalCents([125, 75]));
