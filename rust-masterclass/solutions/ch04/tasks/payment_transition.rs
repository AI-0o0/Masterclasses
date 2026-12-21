#[derive(Debug)]
enum PaymentState {
    Pending,
    Approved { reference: String },
    Rejected { reason: String },
}
fn approve(state: PaymentState, reference: &str) -> Result<PaymentState, PaymentState> {
    match state {
        PaymentState::Pending => Ok(PaymentState::Approved {
            reference: reference.to_owned(),
        }),
        PaymentState::Approved { reference } => Err(PaymentState::Approved { reference }),
        PaymentState::Rejected { reason } => Err(PaymentState::Rejected { reason }),
    }
}
fn main() {
    println!("approved={:?}", approve(PaymentState::Pending, "pay-18"));
    let rejected = PaymentState::Rejected {
        reason: String::from("risk review"),
    };
    println!("rejected_again={:?}", approve(rejected, "pay-19"));
}
