enum Review {
    Authorized { amount_minor: u64 },
    Captured { receipt: String },
    Declined { reason: String },
}
fn decision(review: &Review) -> &'static str {
    match review {
        Review::Authorized { amount_minor } if *amount_minor > 50_000 => "manual-review",
        Review::Authorized { .. } => "authorized",
        Review::Captured { receipt } if receipt.starts_with("rcpt-") => "captured",
        Review::Captured { .. } => "captured-unverified",
        Review::Declined { reason } if reason.is_empty() => "declined-no-reason",
        Review::Declined { .. } => "declined",
    }
}
fn main() {
    let reviews = [
        Review::Authorized {
            amount_minor: 7_500,
        },
        Review::Authorized {
            amount_minor: 75_000,
        },
        Review::Captured {
            receipt: String::from("rcpt-55"),
        },
        Review::Declined {
            reason: String::from("issuer declined"),
        },
    ];
    for review in &reviews {
        println!("{}", decision(review));
    }
}
