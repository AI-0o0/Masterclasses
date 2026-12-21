let latestBalance = 40;
const snapshot = latestBalance;
const readLive = () => latestBalance;
const readSnapshot = () => snapshot;
latestBalance = 55;
console.log(readLive(), readSnapshot());
