const original = { nested: { active: true } };
const copy = structuredClone(original);
copy.nested.active = false;
console.log(original.nested.active, copy.nested.active);
