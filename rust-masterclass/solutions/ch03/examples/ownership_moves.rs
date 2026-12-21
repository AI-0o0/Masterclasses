fn main() {
    let account_id = String::from("acct-42");
    let moved_id = account_id;
    println!("moved owner: {moved_id}");
    let retry_count = 2_u32;
    let copied_count = retry_count;
    println!("copy values: {retry_count} and {copied_count}");
    let audit_label = moved_id.clone();
    println!("two owned values: {moved_id} / {audit_label}");
}
