const callbacks = [];
for (var index = 0; index < 3; index++) callbacks.push(() => index);
console.log(callbacks.map((read) => read()).join(","));
