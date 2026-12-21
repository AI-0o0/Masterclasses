const instant = new Date("2025-01-01T00:00:00.000Z");
const formatted = new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", dateStyle: "short" }).format(instant);
const groups = /^(?<currency>[A-Z]{3})-(?<digits>[0-9]+)$/.exec("USD-250");
console.log(formatted, groups?.groups?.currency, groups?.groups?.digits);
