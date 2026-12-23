const queries = new Map<string, { id: string; status: string; version: number }>([
  ["transfer-1", { id: "transfer-1", status: "settled", version: 3 }],
]);
function getTransfer(id: string) {
  return queries.get(id);
}
console.log("query", getTransfer("transfer-1")?.status);
const command = { type: "transfer.cancel", transferId: "transfer-1" };
console.log("command", command.type);
console.log("query state unchanged", getTransfer("transfer-1")?.version);
