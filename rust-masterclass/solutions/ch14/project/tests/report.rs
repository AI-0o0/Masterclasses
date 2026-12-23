use reporting_cli::{ReportError, build_report, load_config, parse_rows};

const CONFIG: &str = "currency = \"USD\"\nreport_date = \"2026-12-22\"\n";
const CSV: &str = "order_id,customer_email,amount_minor,currency,occurred_at\nord-1,alice@example.com,1250,USD,2026-12-22T10:00:00Z\nord-2,invalid,750,USD,2026-12-22T11:00:00Z\n";

#[test]
fn strict_config_and_report_are_deterministic() {
    let config = load_config(CONFIG).expect("valid config");
    let rows = parse_rows(CSV.as_bytes(), &config.currency).expect("valid CSV");
    let report = build_report(&rows, &config).expect("valid report");
    assert_eq!(report.rows, 2);
    assert_eq!(report.total_minor, 2000);
    assert_eq!(report.invalid_emails, 1);
}

#[test]
fn rejects_currency_mismatch() {
    let config = load_config(CONFIG).expect("valid config");
    let csv = CSV.replace(",USD,", ",EUR,");
    assert!(matches!(
        parse_rows(csv.as_bytes(), &config.currency),
        Err(ReportError::CurrencyMismatch { .. })
    ));
}

#[test]
fn rejects_invalid_timestamp() {
    let config = load_config(CONFIG).expect("valid config");
    let csv = CSV.replace("2026-12-22T10:00:00Z", "not-a-time");
    assert!(matches!(
        parse_rows(csv.as_bytes(), &config.currency),
        Err(ReportError::InvalidTimestamp { .. })
    ));
}

#[test]
fn rejects_unknown_config_fields_and_invalid_civil_dates() {
    assert!(matches!(
        load_config("currency = \"USD\"\nreport_date = \"2026-02-30\"\n"),
        Err(ReportError::InvalidConfig)
    ));
    assert!(
        load_config("currency = \"USD\"\nreport_date = \"2026-12-22\"\nextra = true\n").is_err()
    );
}

#[test]
fn rejects_unknown_and_duplicate_csv_headers() {
    let header = "order_id,customer_email,amount_minor,currency,occurred_at,debug\n";
    assert!(matches!(
        parse_rows(header.as_bytes(), "USD"),
        Err(ReportError::InvalidHeader)
    ));
    let duplicate = "order_id,order_id,amount_minor,currency,occurred_at\n";
    assert!(matches!(
        parse_rows(duplicate.as_bytes(), "USD"),
        Err(ReportError::InvalidHeader)
    ));
}

#[test]
fn checked_total_and_public_report_api_enforce_invariants() {
    let config = load_config(CONFIG).expect("valid config");
    let too_large = format!(
        "order_id,customer_email,amount_minor,currency,occurred_at\na,a@b.c,{},USD,2026-12-22T10:00:00Z\nb,b@b.c,1,USD,2026-12-22T10:00:00Z\n",
        i64::MAX
    );
    let rows = parse_rows(too_large.as_bytes(), "USD").expect("valid rows");
    assert!(matches!(
        build_report(&rows, &config),
        Err(ReportError::Overflow)
    ));

    let wrong_currency = parse_rows(CSV.as_bytes(), "USD").expect("valid rows");
    let mut inconsistent = config;
    inconsistent.currency = "EUR".to_owned();
    assert!(matches!(
        build_report(&wrong_currency, &inconsistent),
        Err(ReportError::CurrencyMismatch { .. })
    ));
}
