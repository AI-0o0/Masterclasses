enum TransferReview {
    Authorized { amount_minor: u64 },
    Captured { receipt: String },
    Declined { reason: String },
}
fn describe(review: &TransferReview) -> String {
    match review {
        TransferReview::Authorized { amount_minor } if *amount_minor > 100_000 => {
            format!("manual review: {amount_minor}")
        }
        TransferReview::Authorized { amount_minor } => {
            format!("authorized: {amount_minor}")
        }
        TransferReview::Captured { receipt } => format!("captured: {receipt}"),
        TransferReview::Declined { reason } => format!("declined: {reason}"),
    }
}
fn main() {
    let reviews = [
        TransferReview::Authorized {
            amount_minor: 25_000,
        },
        TransferReview::Authorized {
            amount_minor: 250_000,
        },
        TransferReview::Captured {
            receipt: String::from("rcpt-204"),
        },
        TransferReview::Declined {
            reason: String::from("limit exceeded"),
        },
    ];
    for review in &reviews {
        println!("{}", describe(review));
    }
}
