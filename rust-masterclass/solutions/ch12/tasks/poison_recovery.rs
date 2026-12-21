use std::sync::{Arc, Mutex};
use std::thread;

fn main() {
    let shared = Arc::new(Mutex::new(10_u32));
    let worker_state = Arc::clone(&shared);
    let _ = thread::spawn(move || {
        let mut value = worker_state.lock().expect("mutex initially healthy");
        *value = 11;
        panic!("simulated failure while holding a lock");
    })
    .join();
    let recovered = match shared.lock() {
        Ok(value) => *value,
        Err(poisoned) => *poisoned.into_inner(),
    };
    println!("recovered_value={recovered}");
}
