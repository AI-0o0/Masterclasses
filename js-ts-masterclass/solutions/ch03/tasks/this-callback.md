# Safe callback task answer

~~~js
const account = {
  balance: 90,
  read() { return this.balance; },
};
const arrowCallback = () => account.read();
const boundCallback = account.read.bind(account);
~~~

Both callbacks return 90 because the arrow performs a property call and bind fixes the receiver.
