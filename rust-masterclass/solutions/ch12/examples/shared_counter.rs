use std::sync::{Arc, Mutex};
use std::thread;

fn main() {
    let total = Arc::new(Mutex::new(0_u64));
    let mut workers = Vec::new();
    for _ in 0..4 {
        let total = Arc::clone(&total);
        workers.push(thread::spawn(move || {
            for _ in 0..1_000 {
                let mut value = total.lock().expect("counter mutex not poisoned");
                *value += 1;
            }
        }));
    }
    for worker in workers {
        worker.join().expect("worker should not panic");
    }
    println!(
        "counter={}",
        *total.lock().expect("counter mutex not poisoned")
    );
}
