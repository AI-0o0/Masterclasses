type Role = "admin" | "operator" | "auditor" | "customer";
const permissions = new Map<Role, ReadonlySet<string>>([
  ["admin", new Set(["transfer:create", "audit:read"])],
  ["operator", new Set(["transfer:create"])],
  ["auditor", new Set(["audit:read"])],
  ["customer", new Set()],
]);
function may(role: Role, action: string): boolean {
  return permissions.get(role)?.has(action) ?? false;
}
console.log("auditor reads audit", may("auditor", "audit:read"));
console.log("operator reads audit", may("operator", "audit:read"));
console.log("customer creates transfer", may("customer", "transfer:create"));
