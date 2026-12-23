use regex::Regex;
use serde::{Deserialize, Serialize};
use std::{error::Error, fmt, io::Read, path::Path};
use time::{Date, Month, OffsetDateTime, format_description::well_known::Rfc3339};

#[derive(Debug, Deserialize)]
pub struct InputRow {
    pub order_id: String,
    pub customer_email: String,
    pub amount_minor: i64,
    pub currency: String,
    pub occurred_at: String,
}

#[derive(Debug, Serialize, PartialEq)]
pub struct Report {
    pub rows: usize,
    pub total_minor: i64,
    pub currency: String,
    pub business_day: String,
    pub invalid_emails: usize,
}

#[derive(Debug)]
pub enum ReportError {
    Csv(csv::Error),
    Json(serde_json::Error),
    Toml(toml::de::Error),
    Io(std::io::Error),
    InvalidHeader,
    CurrencyMismatch { expected: String, found: String },
    InvalidAmount { order_id: String },
    InvalidTimestamp { order_id: String },
    Overflow,
    InvalidConfig,
    Regex(regex::Error),
}

impl fmt::Display for ReportError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Csv(error) => write!(f, "CSV error: {error}"),
            Self::Json(error) => write!(f, "JSON error: {error}"),
            Self::Toml(error) => write!(f, "TOML error: {error}"),
            Self::Io(error) => write!(f, "I/O error: {error}"),
            Self::InvalidHeader => write!(f, "missing required CSV header"),
            Self::CurrencyMismatch { expected, found } => {
                write!(f, "currency mismatch: expected {expected}, found {found}")
            }
            Self::InvalidAmount { order_id } => write!(f, "invalid amount for {order_id}"),
            Self::InvalidTimestamp { order_id } => write!(f, "invalid timestamp for {order_id}"),
            Self::Overflow => write!(f, "total overflow"),
            Self::InvalidConfig => write!(f, "configuration has invalid currency or date"),
            Self::Regex(error) => write!(f, "email pattern failed: {error}"),
        }
    }
}

impl Error for ReportError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::Csv(error) => Some(error),
            Self::Json(error) => Some(error),
            Self::Toml(error) => Some(error),
            Self::Io(error) => Some(error),
            Self::Regex(error) => Some(error),
            _ => None,
        }
    }
}
impl From<csv::Error> for ReportError {
    fn from(error: csv::Error) -> Self {
        Self::Csv(error)
    }
}
impl From<serde_json::Error> for ReportError {
    fn from(error: serde_json::Error) -> Self {
        Self::Json(error)
    }
}
impl From<toml::de::Error> for ReportError {
    fn from(error: toml::de::Error) -> Self {
        Self::Toml(error)
    }
}
impl From<std::io::Error> for ReportError {
    fn from(error: std::io::Error) -> Self {
        Self::Io(error)
    }
}
impl From<regex::Error> for ReportError {
    fn from(error: regex::Error) -> Self {
        Self::Regex(error)
    }
}

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Config {
    pub currency: String,
    pub report_date: String,
}

/// Parse and validate a strict report configuration.
///
/// ```
/// let config = reporting_cli::load_config(
///     "currency = \"USD\"\nreport_date = \"2026-12-22\"\n"
/// )?;
/// assert_eq!(config.currency, "USD");
/// # Ok::<(), reporting_cli::ReportError>(())
/// ```
pub fn load_config(text: &str) -> Result<Config, ReportError> {
    let config: Config = toml::from_str(text)?;
    let valid_currency =
        config.currency.len() == 3 && config.currency.bytes().all(|b| b.is_ascii_uppercase());
    if !valid_currency || !valid_date(&config.report_date) {
        return Err(ReportError::InvalidConfig);
    }
    Ok(config)
}

fn valid_date(text: &str) -> bool {
    if text.len() != 10
        || !text.bytes().enumerate().all(|(i, b)| {
            if i == 4 || i == 7 {
                b == b'-'
            } else {
                b.is_ascii_digit()
            }
        })
    {
        return false;
    }
    let mut parts = text.split('-');
    let (Some(year), Some(month), Some(day), None) =
        (parts.next(), parts.next(), parts.next(), parts.next())
    else {
        return false;
    };
    let (Ok(year), Ok(month), Ok(day)) =
        (year.parse::<i32>(), month.parse::<u8>(), day.parse::<u8>())
    else {
        return false;
    };
    let Ok(month) = Month::try_from(month) else {
        return false;
    };
    Date::from_calendar_date(year, month, day).is_ok()
}

pub fn parse_rows<R: Read>(
    reader: R,
    expected_currency: &str,
) -> Result<Vec<InputRow>, ReportError> {
    let mut csv = csv::ReaderBuilder::new()
        .trim(csv::Trim::All)
        .from_reader(reader);
    let headers = csv.headers()?.clone();
    let required = [
        "order_id",
        "customer_email",
        "amount_minor",
        "currency",
        "occurred_at",
    ];
    if headers.len() != required.len()
        || !required
            .iter()
            .all(|name| headers.iter().any(|header| header == *name))
    {
        return Err(ReportError::InvalidHeader);
    }
    if headers.iter().any(|name| !required.contains(&name)) {
        return Err(ReportError::InvalidHeader);
    }
    let mut rows = Vec::new();
    for record in csv.deserialize() {
        let row: InputRow = record?;
        if row.currency != expected_currency {
            return Err(ReportError::CurrencyMismatch {
                expected: expected_currency.to_owned(),
                found: row.currency,
            });
        }
        if row.amount_minor <= 0 {
            return Err(ReportError::InvalidAmount {
                order_id: row.order_id,
            });
        }
        if OffsetDateTime::parse(&row.occurred_at, &Rfc3339).is_err() {
            return Err(ReportError::InvalidTimestamp {
                order_id: row.order_id,
            });
        }
        rows.push(row);
    }
    Ok(rows)
}

pub fn build_report(rows: &[InputRow], config: &Config) -> Result<Report, ReportError> {
    let valid_currency =
        config.currency.len() == 3 && config.currency.bytes().all(|b| b.is_ascii_uppercase());
    if !valid_currency || !valid_date(&config.report_date) {
        return Err(ReportError::InvalidConfig);
    }
    if let Some(row) = rows.iter().find(|row| row.currency != config.currency) {
        return Err(ReportError::CurrencyMismatch {
            expected: config.currency.clone(),
            found: row.currency.clone(),
        });
    }
    for row in rows {
        if row.amount_minor <= 0 {
            return Err(ReportError::InvalidAmount {
                order_id: row.order_id.clone(),
            });
        }
        if OffsetDateTime::parse(&row.occurred_at, &Rfc3339).is_err() {
            return Err(ReportError::InvalidTimestamp {
                order_id: row.order_id.clone(),
            });
        }
    }
    let email = Regex::new(r"^[^@\s]+@[^@\s]+\.[^@\s]+$")?;
    let total_minor = rows
        .iter()
        .try_fold(0_i64, |total, row| total.checked_add(row.amount_minor))
        .ok_or(ReportError::Overflow)?;
    let invalid_emails = rows
        .iter()
        .filter(|row| !email.is_match(&row.customer_email))
        .count();
    Ok(Report {
        rows: rows.len(),
        total_minor,
        currency: config.currency.clone(),
        business_day: config.report_date.clone(),
        invalid_emails,
    })
}

pub fn report_json(report: &Report) -> Result<String, ReportError> {
    Ok(serde_json::to_string_pretty(report)?)
}

pub fn read_input(path: &Path) -> Result<String, ReportError> {
    Ok(std::fs::read_to_string(path)?)
}
