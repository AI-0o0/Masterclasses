fn accept_record(account_id: String) {
    println!("record owns {account_id}");
}
fn main() {
    let account_id = String::from("acct-42");
    let retries = 2_u32;
    let retries_copy = retries;
    accept_record(account_id);
    println!("retries={retries} and copy={retries_copy}");
}
