use transaction_categorizer::{ReportError, Transaction, build_report};

fn transaction(id: &str, category: &str, amount_minor: i64) -> Transaction {
    Transaction::new(id.to_owned(), category.to_owned(), amount_minor)
}

#[test]
fn groups_refunds_and_orders_categories_deterministically() {
    let report = build_report(&[
        transaction("txn-1", "shipping", 400),
        transaction("txn-2", "hardware", 2_500),
        transaction("txn-3", "hardware", -500),
    ])
    .expect("small report should not overflow");
    let rows: Vec<_> = report.category_totals().iter().collect();
    assert_eq!(rows[0].0, "hardware");
    assert_eq!(rows[0].1, &2_000);
    assert_eq!(rows[1].0, "shipping");
    assert_eq!(report.grand_total(), 2_400);
}

#[test]
fn reports_category_overflow_without_panicking() {
    let result = build_report(&[
        transaction("txn-1", "hardware", i64::MAX),
        transaction("txn-2", "hardware", 1),
    ]);
    assert_eq!(result, Err(ReportError::CategoryOverflow));
}

#[test]
fn reports_grand_total_overflow_across_categories_without_panicking() {
    let result = build_report(&[
        transaction("txn-1", "hardware", i64::MAX),
        transaction("txn-2", "shipping", 1),
    ]);
    assert_eq!(result, Err(ReportError::GrandTotalOverflow));
}
