fn main() {
    let prefix = String::from("payment");
    let label = move |id: &str| format!("{prefix}:{id}");
    println!("{}", label("txn-9"));
}
