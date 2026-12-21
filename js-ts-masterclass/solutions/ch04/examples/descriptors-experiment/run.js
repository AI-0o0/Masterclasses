const sample = { count: 1 };
Object.preventExtensions(sample);
console.log(Reflect.set(sample, "extra", true));
Object.seal(sample);
console.log(Object.isSealed(sample));
Object.freeze(sample);
console.log(Object.isFrozen(sample));
