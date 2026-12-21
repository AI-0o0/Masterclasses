#[derive(Debug)]
enum PaymentState {
    Created,
    Authorized { authorization_code: String },
    Captured { receipt: String, amount_minor: u64 },
    Failed { reason: String },
}
fn parse_amount(input: &str) -> Result<u64, std::num::ParseIntError> {
    input.parse()
}
fn main() {
    let payment = PaymentState::Captured {
        receipt: String::from("rcpt-204"),
        amount_minor: 2_450,
    };
    println!("payment={payment:?}");
    let summary = match &payment {
        PaymentState::Created => String::from("created"),
        PaymentState::Authorized { authorization_code } => {
            format!("authorized {authorization_code}")
        }
        PaymentState::Captured {
            receipt,
            amount_minor,
        } => format!("captured {receipt} amount={amount_minor}"),
        PaymentState::Failed { reason } => format!("failed {reason}"),
    };
    println!("summary={summary}");
    let missing_authorization: Option<&str> = match &payment {
        PaymentState::Authorized { authorization_code } => Some(authorization_code),
        _ => None,
    };
    println!("authorization={missing_authorization:?}");
    println!("parsed={:?}", parse_amount("2450"));
    let _created = PaymentState::Created;
    let _authorized = PaymentState::Authorized {
        authorization_code: String::from("auth-9"),
    };
    let _failed = PaymentState::Failed {
        reason: String::from("issuer unavailable"),
    };
}
