mod fees {
    pub struct Schedule {
        basis_points: u16,
    }

    impl Schedule {
        pub fn new(basis_points: u16) -> Self {
            Self { basis_points }
        }

        pub fn fee_for(&self, amount_minor: u64) -> u64 {
            amount_minor * u64::from(self.basis_points) / 10_000
        }
    }
}

pub use fees::Schedule;

fn main() {
    let schedule = Schedule::new(125);
    println!("fee_minor={}", schedule.fee_for(20_000));
}
