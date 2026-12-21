trait Quote {
    fn amount_minor(&self) -> i64;
    fn channel(&self) -> &str;

    fn summary(&self) -> String {
        format!("{}: {} minor units", self.channel(), self.amount_minor())
    }
}

struct TransferQuote {
    amount_minor: i64,
}

impl Quote for TransferQuote {
    fn amount_minor(&self) -> i64 {
        self.amount_minor
    }

    fn channel(&self) -> &str {
        "bank transfer"
    }
}

fn main() {
    let quote = TransferQuote {
        amount_minor: 1_250,
    };
    println!("{}", quote.summary());
}
