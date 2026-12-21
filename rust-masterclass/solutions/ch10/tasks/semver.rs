#[derive(Debug, Eq, Ord, PartialEq, PartialOrd)]
struct Version {
    major: u64,
    minor: u64,
    patch: u64,
}

fn main() {
    let before = Version {
        major: 1,
        minor: 4,
        patch: 2,
    };
    let after = Version {
        major: 1,
        minor: 5,
        patch: 0,
    };
    println!("upgrade_available={}", after > before);
}
