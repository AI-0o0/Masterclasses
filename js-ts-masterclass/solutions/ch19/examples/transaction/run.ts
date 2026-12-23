const transaction = [
  "BEGIN",
  "SELECT id, balance_minor FROM accounts WHERE id IN ($1, $2) ORDER BY id FOR UPDATE",
  "INSERT INTO ledger_entries (transfer_id, account_id, amount_minor) VALUES ($3, $1, $4), ($3, $2, $5)",
  "UPDATE accounts SET balance_minor = balance_minor + $4 WHERE id = $1",
  "UPDATE accounts SET balance_minor = balance_minor + $5 WHERE id = $2",
  "COMMIT",
];
console.log(transaction.join("\n"));
