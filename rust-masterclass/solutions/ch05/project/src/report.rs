use std::collections::BTreeMap;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Transaction {
    id: String,
    category: String,
    amount_minor: i64,
}

impl Transaction {
    pub fn new(id: String, category: String, amount_minor: i64) -> Self {
        Self {
            id,
            category,
            amount_minor,
        }
    }

    pub fn id(&self) -> &str {
        &self.id
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ReportError {
    CategoryOverflow,
    GrandTotalOverflow,
}

#[derive(Debug, PartialEq, Eq)]
pub struct Report {
    category_totals: BTreeMap<String, i64>,
    grand_total: i64,
}

impl Report {
    pub fn category_totals(&self) -> &BTreeMap<String, i64> {
        &self.category_totals
    }

    pub fn grand_total(&self) -> i64 {
        self.grand_total
    }
}

pub fn build_report(transactions: &[Transaction]) -> Result<Report, ReportError> {
    let mut category_totals = BTreeMap::new();
    let mut grand_total = 0_i64;
    for transaction in transactions {
        let category_total = category_totals
            .entry(transaction.category.clone())
            .or_insert(0_i64);
        *category_total = category_total
            .checked_add(transaction.amount_minor)
            .ok_or(ReportError::CategoryOverflow)?;
        grand_total = grand_total
            .checked_add(transaction.amount_minor)
            .ok_or(ReportError::GrandTotalOverflow)?;
    }
    Ok(Report {
        category_totals,
        grand_total,
    })
}
