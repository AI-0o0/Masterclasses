fn main() {
    let label = String::from("café");
    println!(
        "bytes={} chars={} first={}",
        label.len(),
        label.chars().count(),
        label.chars().next().unwrap_or('?')
    );
    println!("prefix={}", &label[..3]);

    let mut memo = String::with_capacity(8);
    memo.push_str("paid");
    let starting_capacity = memo.capacity();
    memo.push('!');
    println!(
        "memo={} capacity_covers_text={}",
        memo,
        memo.capacity() >= memo.len()
    );
    println!("started_with_room={}", starting_capacity >= 8);
}
