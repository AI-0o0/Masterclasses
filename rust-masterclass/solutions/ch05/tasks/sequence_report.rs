use std::collections::VecDeque;

fn main() {
    let mut quantities = vec![3_u16, 7, 2];
    quantities.push(5);
    let mut shipments = VecDeque::from(["ship-4", "ship-5"]);
    let next = shipments.pop_front().unwrap_or("none");
    println!(
        "items={} sum={} next={next}",
        quantities.len(),
        quantities.iter().sum::<u16>()
    );
}
