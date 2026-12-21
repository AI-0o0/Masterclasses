# Composition task answer

~~~js
const subtotal = (lines) => lines.reduce((sum, line) => sum + line, 0);
const addFee = (fee) => (amount) => amount + fee;
const result = addFee(75)(subtotal([500, 250]));
~~~

The result is 825. Each function depends only on its arguments and does not mutate the input array.
