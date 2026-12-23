fn take_limit(input: &str, max_rows: usize) -> Result<(usize, bool), csv::Error> {
    let mut reader = csv::Reader::from_reader(input.as_bytes());
    let mut count = 0;
    let mut truncated = false;
    for row in reader.deserialize::<(String, i64)>() {
        let _record = row?;
        if count == max_rows {
            truncated = true;
            break;
        }
        count += 1;
    }
    Ok((count, truncated))
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = "order_id,amount_minor\nord-1,100\nord-2,200\n";
    let (rows, truncated) = take_limit(input, 1)?;
    println!("max_rows=1 truncated={truncated} rows={rows}");
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::take_limit;

    const CSV: &str = "order_id,amount_minor\nord-1,100\nord-2,200\n";

    #[test]
    fn zero_limit_reports_nonempty_input_as_truncated() {
        assert_eq!(take_limit(CSV, 0).expect("valid CSV"), (0, true));
    }

    #[test]
    fn exact_limit_is_not_truncated() {
        assert_eq!(take_limit(CSV, 2).expect("valid CSV"), (2, false));
    }
}
