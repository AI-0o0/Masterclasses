mod account {
    pub struct AccountId(u64);

    impl AccountId {
        pub fn new(value: u64) -> Self {
            Self(value)
        }

        pub fn value(&self) -> u64 {
            self.0
        }
    }
}

pub use account::AccountId;

fn main() {
    let account_id = AccountId::new(42);
    println!("account_id={}", account_id.value());
}
