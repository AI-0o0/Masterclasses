use std::collections::VecDeque;

fn main() {
    let mut stock = vec![12_u32, 8, 0];
    stock.push(5);
    println!("stock={stock:?} first={:?}", stock.first());

    let mut pending = VecDeque::from(["order-17", "order-18"]);
    let current = pending.pop_front().unwrap_or("none");
    pending.push_back("order-19");
    println!("current={current} next={pending:?}");
}
