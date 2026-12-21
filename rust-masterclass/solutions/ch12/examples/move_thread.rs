use std::thread;

fn main() {
    let payment_minor = 750;
    let worker = thread::spawn(move || payment_minor * 2);
    let doubled = worker.join().expect("worker should not panic");
    println!("doubled_minor={doubled}");
}
