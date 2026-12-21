use std::thread;

fn main() {
    let account_balances = [1_200_u64, 800, 450, 550];
    let total = thread::scope(|scope| {
        let (first, second) = account_balances.split_at(2);
        let first_total = scope.spawn(|| first.iter().sum::<u64>());
        let second_total = scope.spawn(|| second.iter().sum::<u64>());
        first_total.join().expect("first worker should not panic")
            + second_total.join().expect("second worker should not panic")
    });
    println!("balance_total={total}");
}
