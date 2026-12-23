use std::future::{Future, ready};
use std::task::{Context, Poll, Waker};
async fn authorize(id: u64) -> String {
    ready(()).await;
    format!("authorized={id}")
}
fn main() {
    let mut context = Context::from_waker(Waker::noop());
    let mut future = Box::pin(authorize(512));
    // No body work occurs before this call; our child future is immediately Ready.
    if let Poll::Ready(result) = future.as_mut().poll(&mut context) {
        println!("{result}");
    }
}
