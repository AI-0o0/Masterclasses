use std::collections::BTreeMap;

trait AccountReader {
    fn balance_minor(&self, account_id: u64) -> Option<i64>;
}

struct MemoryAccounts(BTreeMap<u64, i64>);

impl AccountReader for MemoryAccounts {
    fn balance_minor(&self, account_id: u64) -> Option<i64> {
        self.0.get(&account_id).copied()
    }
}

fn can_cover<R: AccountReader>(accounts: &R, account_id: u64, amount_minor: i64) -> bool {
    accounts
        .balance_minor(account_id)
        .is_some_and(|balance| balance >= amount_minor)
}

fn main() {
    let accounts = MemoryAccounts(BTreeMap::from([(18, 5_000)]));
    println!("transfer_allowed={}", can_cover(&accounts, 18, 1_250));
}
