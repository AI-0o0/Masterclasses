use std::collections::BTreeMap;
use std::error::Error;
use std::fmt;

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub enum Severity {
    Error,
    Info,
    Warn,
}

impl Severity {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Error => "ERROR",
            Self::Info => "INFO",
            Self::Warn => "WARN",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct LogEntry {
    severity: Severity,
    message: String,
}

impl LogEntry {
    pub fn severity(&self) -> Severity {
        self.severity
    }

    pub fn message(&self) -> &str {
        &self.message
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum LogParseError {
    MissingMessage,
    UnknownSeverity(String),
}

impl fmt::Display for LogParseError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::MissingMessage => write!(formatter, "log row needs a severity and message"),
            Self::UnknownSeverity(severity) => {
                write!(formatter, "unknown log severity {severity}")
            }
        }
    }
}

impl Error for LogParseError {}

#[derive(Debug, Default, PartialEq, Eq)]
pub struct LogSummary {
    counts: BTreeMap<Severity, usize>,
    alerts: Vec<String>,
}

impl LogSummary {
    pub fn counts(&self) -> &BTreeMap<Severity, usize> {
        &self.counts
    }

    pub fn alerts(&self) -> &[String] {
        &self.alerts
    }
}

pub fn parse_line(line: &str) -> Result<LogEntry, LogParseError> {
    let Some((raw_severity, message)) = line.split_once(' ') else {
        return Err(LogParseError::MissingMessage);
    };
    if message.trim().is_empty() {
        return Err(LogParseError::MissingMessage);
    }
    let severity = match raw_severity {
        "ERROR" => Severity::Error,
        "INFO" => Severity::Info,
        "WARN" => Severity::Warn,
        unknown => return Err(LogParseError::UnknownSeverity(unknown.to_owned())),
    };
    Ok(LogEntry {
        severity,
        message: message.trim().to_owned(),
    })
}

pub fn analyze_logs<'a>(
    lines: impl IntoIterator<Item = &'a str>,
) -> Result<LogSummary, LogParseError> {
    lines
        .into_iter()
        .filter(|line| !line.trim().is_empty())
        .map(parse_line)
        .try_fold(LogSummary::default(), |mut summary, entry| {
            let entry = entry?;
            *summary.counts.entry(entry.severity).or_default() += 1;
            if entry.severity == Severity::Error {
                summary.alerts.push(entry.message);
            }
            Ok(summary)
        })
}
