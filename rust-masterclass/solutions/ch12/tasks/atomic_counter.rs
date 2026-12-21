use std::sync::Arc;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::thread;

fn main() {
    let completed = Arc::new(AtomicUsize::new(0));
    let workers: Vec<_> = (0..3)
        .map(|_| {
            let completed = Arc::clone(&completed);
            thread::spawn(move || completed.fetch_add(1, Ordering::Relaxed))
        })
        .collect();
    for worker in workers {
        worker.join().expect("worker should not panic");
    }
    println!("completed={}", completed.load(Ordering::Relaxed));
}
