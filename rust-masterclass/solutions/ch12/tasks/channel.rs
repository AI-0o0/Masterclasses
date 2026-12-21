use std::sync::mpsc;
use std::thread;

fn main() {
    let (sender, receiver) = mpsc::channel();
    let worker = thread::spawn(move || {
        sender
            .send("settlement complete")
            .expect("receiver is alive");
    });
    let message = receiver.recv().expect("worker sends one message");
    worker.join().expect("worker should not panic");
    println!("message={message}");
}
