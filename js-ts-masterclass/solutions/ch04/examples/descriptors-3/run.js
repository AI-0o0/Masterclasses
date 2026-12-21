const record = { nested: { status: "open" } };
Object.freeze(record);
record.nested.status = "closed";
console.log(record.nested.status);
