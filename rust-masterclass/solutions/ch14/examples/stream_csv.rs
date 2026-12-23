use std::io::{BufReader, Cursor};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = b"order_id,amount_minor\nord-1,1250\nord-2,750\n";
    let reader = BufReader::new(Cursor::new(input));
    let mut csv = csv::Reader::from_reader(reader);
    let mut rows = 0_usize;
    let mut total = 0_i64;
    for record in csv.deserialize::<(String, i64)>() {
        let (_order_id, amount) = record?;
        total = total.checked_add(amount).ok_or("amount overflow")?;
        rows += 1;
    }
    println!("rows={rows} total_minor={total}");
    Ok(())
}
