fn longer<'a>(left: &'a str, right: &'a str) -> &'a str {
    if left.len() >= right.len() {
        left
    } else {
        right
    }
}
#[derive(Debug)]
struct MemoView<'a> {
    account: &'a str,
    memo: &'a str,
}
fn main() {
    let account = String::from("acct-42");
    let text = String::from("monthly invoice");
    let view = MemoView {
        account: &account,
        memo: &text,
    };
    println!(
        "account={} longer={}",
        view.account,
        longer(view.memo, "paid")
    );
}
