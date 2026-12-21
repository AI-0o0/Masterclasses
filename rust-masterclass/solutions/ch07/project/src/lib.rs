use std::error::Error;
use std::fmt;
use std::fs::File;
use std::io::{self, BufRead, BufReader};
use std::num::ParseIntError;
use std::path::Path;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Expense {
    description: String,
    amount_minor: u64,
}

impl Expense {
    pub fn new(description: String, amount_minor: u64) -> Result<Self, ExpenseError> {
        if description.trim().is_empty() {
            return Err(ExpenseError::EmptyDescription);
        }
        if amount_minor == 0 {
            return Err(ExpenseError::ZeroAmount { line: None });
        }
        Ok(Self {
            description,
            amount_minor,
        })
    }

    pub fn description(&self) -> &str {
        &self.description
    }

    pub fn amount_minor(&self) -> u64 {
        self.amount_minor
    }
}

#[derive(Debug)]
pub enum ExpenseError {
    Io(io::Error),
    FileOpen { path: String, source: io::Error },
    MalformedLine { line: usize },
    EmptyDescription,
    InvalidAmount { line: usize, source: ParseIntError },
    ZeroAmount { line: Option<usize> },
    TotalOverflow,
}

impl fmt::Display for ExpenseError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Io(_) => write!(formatter, "could not read expense data"),
            Self::FileOpen { path, .. } => write!(formatter, "could not open expense file {path}"),
            Self::MalformedLine { line } => {
                write!(formatter, "line {line} must contain description,amount")
            }
            Self::EmptyDescription => write!(formatter, "expense description cannot be empty"),
            Self::InvalidAmount { line, .. } => {
                write!(formatter, "line {line} has an invalid integer amount")
            }
            Self::ZeroAmount { line: None } => {
                write!(formatter, "expense amount must be greater than zero")
            }
            Self::ZeroAmount { line: Some(line) } => {
                write!(formatter, "line {line} has a zero amount")
            }
            Self::TotalOverflow => write!(formatter, "expense total exceeds u64"),
        }
    }
}

impl Error for ExpenseError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::Io(source) | Self::FileOpen { source, .. } => Some(source),
            Self::InvalidAmount { source, .. } => Some(source),
            Self::MalformedLine { .. }
            | Self::EmptyDescription
            | Self::ZeroAmount { .. }
            | Self::TotalOverflow => None,
        }
    }
}

pub fn parse_expense_line(line_number: usize, line: &str) -> Result<Expense, ExpenseError> {
    let Some((description, amount)) = line.split_once(',') else {
        return Err(ExpenseError::MalformedLine { line: line_number });
    };
    let description = description.trim();
    if description.is_empty() {
        return Err(ExpenseError::EmptyDescription);
    }
    let amount_minor =
        amount
            .trim()
            .parse::<u64>()
            .map_err(|source| ExpenseError::InvalidAmount {
                line: line_number,
                source,
            })?;
    if amount_minor == 0 {
        return Err(ExpenseError::ZeroAmount {
            line: Some(line_number),
        });
    }
    Ok(Expense {
        description: description.to_owned(),
        amount_minor,
    })
}

pub fn read_expenses<R: BufRead>(reader: R) -> Result<Vec<Expense>, ExpenseError> {
    let mut expenses = Vec::new();
    for (index, line) in reader.lines().enumerate() {
        let line_number = index + 1;
        let line = line.map_err(ExpenseError::Io)?;
        if line.trim().is_empty() {
            continue;
        }
        expenses.push(parse_expense_line(line_number, &line)?);
    }
    Ok(expenses)
}

pub fn read_expenses_from_path(path: impl AsRef<Path>) -> Result<Vec<Expense>, ExpenseError> {
    let path = path.as_ref();
    let file = File::open(path).map_err(|source| ExpenseError::FileOpen {
        path: path.display().to_string(),
        source,
    })?;
    read_expenses(BufReader::new(file))
}

pub fn total_minor(expenses: &[Expense]) -> Result<u64, ExpenseError> {
    expenses.iter().try_fold(0_u64, |total, expense| {
        total
            .checked_add(expense.amount_minor)
            .ok_or(ExpenseError::TotalOverflow)
    })
}
