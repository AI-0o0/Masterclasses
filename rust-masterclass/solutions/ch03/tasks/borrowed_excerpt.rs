#[derive(Debug)]
struct Excerpt<'a> {
    customer: &'a str,
    note: &'a str,
}
fn longer<'a>(left: &'a str, right: &'a str) -> &'a str {
    if left.len() >= right.len() {
        left
    } else {
        right
    }
}
fn main() {
    let customer = String::from("cust-9");
    let note = String::from("refund requested");
    let excerpt = Excerpt {
        customer: &customer,
        note: &note,
    };
    println!(
        "customer={} note={} selected={}",
        excerpt.customer,
        excerpt.note,
        longer(excerpt.note, "refund")
    );
}
