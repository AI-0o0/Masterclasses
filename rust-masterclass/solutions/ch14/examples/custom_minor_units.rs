use serde::{Deserialize, Deserializer, Serialize, Serializer, de::Error};

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
struct Payment {
    #[serde(rename = "paymentId")]
    payment_id: String,
    #[serde(
        serialize_with = "minor_units::serialize",
        deserialize_with = "minor_units::deserialize"
    )]
    amount_minor: i64,
}

mod minor_units {
    use super::*;

    pub fn serialize<S>(value: &i64, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: Serializer,
    {
        serializer.serialize_str(&value.to_string())
    }

    pub fn deserialize<'de, D>(deserializer: D) -> Result<i64, D::Error>
    where
        D: Deserializer<'de>,
    {
        let text = String::deserialize(deserializer)?;
        text.parse().map_err(D::Error::custom)
    }
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = r#"{"paymentId":"pay-18","amount_minor":"250"}"#;
    let payment: Payment = serde_json::from_str(input)?;
    println!("{}", serde_json::to_string(&payment)?);
    Ok(())
}
