use serde::Deserialize;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct ReportConfig {
    currency: String,
    max_rows: usize,
    #[serde(default)]
    include_invalid: bool,
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let config: ReportConfig =
        toml::from_str("currency = \"USD\"\nmax_rows = 100\ninclude_invalid = true\n")?;
    println!(
        "currency={} max_rows={} include_invalid={}",
        config.currency, config.max_rows, config.include_invalid
    );
    Ok(())
}
