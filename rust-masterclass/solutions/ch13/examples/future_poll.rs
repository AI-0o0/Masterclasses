use std::future::Future;
use std::future::ready;
use std::task::{Context, Poll, Waker};

async fn authorize_payment(payment_id: u64) -> String {
    ready(()).await;
    format!("authorized={payment_id}")
}

fn main() {
    let mut context = Context::from_waker(Waker::noop());
    let mut authorization = Box::pin(authorize_payment(418));

    match authorization.as_mut().poll(&mut context) {
        Poll::Ready(message) => println!("{message}"),
        Poll::Pending => println!("authorization is pending"),
    }
}
