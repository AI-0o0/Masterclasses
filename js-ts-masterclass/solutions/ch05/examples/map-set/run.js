const uniqueAccounts = new Set(["ac-1", "ac-1", "ac-2"]);
const labels = new Map([["ac-1", "operating"], ["ac-2", "reserve"]]);
console.log(uniqueAccounts.size, labels.get("ac-2"));
