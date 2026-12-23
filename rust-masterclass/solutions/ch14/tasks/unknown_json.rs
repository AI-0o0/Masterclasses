use serde::Deserialize;

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Payment {
    payment_id: String,
}

fn main() {
    let input = r#"{"payment_id":"pay-8","debug":true}"#;
    let decoded = serde_json::from_str::<Payment>(input);
    if let Ok(payment) = decoded {
        println!("accepted={}", payment.payment_id);
    } else {
        println!("rejected_unknown=true");
    }
}
