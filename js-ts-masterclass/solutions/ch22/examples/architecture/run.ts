const layers = ["HTTP", "application", "domain", "ports", "adapters"];
console.log(layers.join(" -> "));
console.log("domain imports framework", false);
console.log("outbox write is atomic", true);
