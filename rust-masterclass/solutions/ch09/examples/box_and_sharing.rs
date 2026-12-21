use std::rc::{Rc, Weak};
use std::sync::Arc;

fn main() {
    let boxed = Box::new(String::from("owned on the heap"));
    println!("boxed={boxed}");

    let shared = Rc::new(String::from("single-thread owner"));
    let weak: Weak<String> = Rc::downgrade(&shared);
    let second_owner = Rc::clone(&shared);
    println!(
        "rc_owners={} weak_alive={}",
        Rc::strong_count(&shared),
        weak.upgrade().is_some()
    );
    drop(shared);
    drop(second_owner);
    println!("weak_after_owners={}", weak.upgrade().is_some());

    let shared_across_threads = Arc::new(vec!["read-only", "shared"]);
    let another_owner = Arc::clone(&shared_across_threads);
    println!(
        "arc_owners={} first={}",
        Arc::strong_count(&shared_across_threads),
        another_owner[0]
    );
}
