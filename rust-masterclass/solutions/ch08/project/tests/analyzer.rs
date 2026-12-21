use log_analyzer::{LogParseError, Severity, analyze_logs, parse_line};

#[test]
fn counts_are_stable_and_errors_become_alerts() {
    let summary = analyze_logs([
        "WARN retry scheduled",
        "ERROR payment rejected",
        "INFO request accepted",
        "INFO settlement complete",
    ])
    .expect("fixture rows are valid");
    assert_eq!(summary.counts().get(&Severity::Error), Some(&1));
    assert_eq!(summary.counts().get(&Severity::Info), Some(&2));
    assert_eq!(summary.alerts(), ["payment rejected"]);
}

#[test]
fn skips_blank_lines_but_rejects_unknown_severity() {
    let summary = analyze_logs(["", "INFO accepted", "   "]).expect("blank lines are ignored");
    assert_eq!(summary.counts().get(&Severity::Info), Some(&1));
    assert_eq!(
        parse_line("TRACE internal detail"),
        Err(LogParseError::UnknownSeverity("TRACE".to_owned()))
    );
}

#[test]
fn rejects_rows_without_a_message() {
    assert_eq!(parse_line("ERROR"), Err(LogParseError::MissingMessage));
}
