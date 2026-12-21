fn transaction_at<'a>(rows: &[&'a str], index: usize) -> Result<&'a str, &'static str> {
    rows.get(index)
        .copied()
        .ok_or("transaction index is out of range")
}

fn main() {
    let rows = ["txn-1,1250", "txn-2,400"];
    println!("first={}", transaction_at(&rows, 0).unwrap_or("missing"));
    println!("third={:?}", transaction_at(&rows, 2));
}
