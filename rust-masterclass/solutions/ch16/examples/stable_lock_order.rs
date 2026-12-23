use sqlx::{Postgres, query};

fn main() {
    let mut account_ids = [91_i64, 17_i64];
    account_ids.sort_unstable();
    let _lock_query =
        query::<Postgres>("SELECT id FROM accounts WHERE id = ANY($1) ORDER BY id FOR UPDATE")
            .bind(account_ids.to_vec());
    println!("lock_order={},{}", account_ids[0], account_ids[1]);
}
