const oldCallbacks = [];
for (var i = 0; i < 3; i++) oldCallbacks.push(() => i);
const newCallbacks = [];
for (let j = 0; j < 3; j++) newCallbacks.push(() => j);
console.log(oldCallbacks.map((read) => read()).join(","));
console.log(newCallbacks.map((read) => read()).join(","));
