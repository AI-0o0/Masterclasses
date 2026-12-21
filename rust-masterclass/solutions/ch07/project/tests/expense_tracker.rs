use expense_tracker::{
    Expense, ExpenseError, parse_expense_line, read_expenses, read_expenses_from_path, total_minor,
};
use std::io::Cursor;

#[test]
fn parses_fixture_and_calculates_checked_total() {
    let expenses = read_expenses_from_path("fixtures/expenses.csv").expect("fixture is valid");
    assert_eq!(expenses.len(), 3);
    assert_eq!(expenses[0].description(), "coffee");
    assert_eq!(total_minor(&expenses).expect("small total"), 1_825);
}

#[test]
fn parser_reports_line_and_source_for_invalid_amount() {
    let error = parse_expense_line(4, "lunch,not-money").expect_err("invalid amount");
    assert!(matches!(error, ExpenseError::InvalidAmount { line: 4, .. }));
    assert!(std::error::Error::source(&error).is_some());
}

#[test]
fn rejects_malformed_zero_and_empty_descriptions() {
    assert!(matches!(
        parse_expense_line(2, "missing delimiter"),
        Err(ExpenseError::MalformedLine { line: 2 })
    ));
    assert!(matches!(
        parse_expense_line(3, "coffee,0"),
        Err(ExpenseError::ZeroAmount { line: Some(3) })
    ));
    assert!(matches!(
        parse_expense_line(3, " ,100"),
        Err(ExpenseError::EmptyDescription)
    ));
}

#[test]
fn detects_total_overflow_and_input_io_failure() {
    let expenses = vec![
        Expense::new("large".to_owned(), u64::MAX).expect("positive amount"),
        Expense::new("one".to_owned(), 1).expect("positive amount"),
    ];
    assert!(matches!(
        total_minor(&expenses),
        Err(ExpenseError::TotalOverflow)
    ));
    let invalid_utf8 = Cursor::new(vec![0xff]);
    assert!(matches!(
        read_expenses(invalid_utf8),
        Err(ExpenseError::Io(_))
    ));
}
