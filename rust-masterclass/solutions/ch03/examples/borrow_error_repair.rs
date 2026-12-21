fn print_account_id(account_id: &str) {
    println!("account={account_id}");
}
fn main() {
    let account_id = String::from("acct-42");
    let owner = account_id;
    print_account_id(&owner);
    println!("owner={owner}");
}
