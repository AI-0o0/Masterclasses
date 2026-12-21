const original = { nested: { active: true } };
const copy = { ...original };
copy.nested.active = false;
console.log(original.nested.active);
