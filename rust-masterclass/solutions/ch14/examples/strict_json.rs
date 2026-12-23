use serde::{Deserialize, Serialize};

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
struct Payment {
    #[serde(rename = "paymentId")]
    payment_id: String,
    amount_minor: i64,
    #[serde(default)]
    note: Option<String>,
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = r#"{"paymentId":"pay-17","amount_minor":250}"#;
    let payment: Payment = serde_json::from_str(input)?;
    println!("{}", serde_json::to_string(&payment)?);
    Ok(())
}
