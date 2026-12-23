const delivered = new Set<string>();
const acknowledgements = ["event-1", "event-1", "event-2"];
let applied = 0;
for (const id of acknowledgements) {
  if (delivered.has(id)) continue;
  delivered.add(id);
  applied += 1;
}
console.log("received", acknowledgements.length);
console.log("applied", applied);
