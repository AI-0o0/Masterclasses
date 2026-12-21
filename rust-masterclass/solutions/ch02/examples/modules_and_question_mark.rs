mod pricing {
    pub(crate) fn parse_minor_units(input: &str) -> Result<u64, std::num::ParseIntError> {
        input.parse()
    }
    pub fn quote(input: &str) -> Result<u64, std::num::ParseIntError> {
        let subtotal = parse_minor_units(input)?;
        Ok(subtotal + 25)
    }
}
fn main() {
    match pricing::quote("2000") {
        Ok(total) => println!("quote={total}"),
        Err(error) => println!("invalid quote: {error}"),
    }
    println!("bad_input={}", pricing::quote("two thousand").is_err());
}
