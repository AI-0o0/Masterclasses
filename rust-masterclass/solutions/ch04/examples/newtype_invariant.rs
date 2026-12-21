use std::num::NonZeroU32;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
struct PositiveQuantity(NonZeroU32);
impl PositiveQuantity {
    fn new(value: u32) -> Option<Self> {
        NonZeroU32::new(value).map(Self)
    }
    fn get(self) -> u32 {
        self.0.get()
    }
}
#[derive(Debug, PartialEq, Eq)]
struct StockCode(String);
impl StockCode {
    fn parse(input: &str) -> Option<Self> {
        let valid = !input.is_empty()
            && input
                .bytes()
                .all(|byte| byte.is_ascii_uppercase() || byte.is_ascii_digit() || byte == b'-');
        valid.then(|| Self(input.to_owned()))
    }
}
fn main() {
    let quantity = PositiveQuantity::new(3);
    let stock_code = StockCode::parse("SKU-17");
    println!("quantity={:?}", quantity.map(PositiveQuantity::get));
    println!("invalid_zero={:?}", PositiveQuantity::new(0));
    println!("stock_code={stock_code:?}");
    println!("invalid_code={:?}", StockCode::parse("sku 17"));
}
