trait Processor {
    fn name(&self) -> &str;
    fn fee_minor(&self, amount_minor: u64) -> u64;
}

struct CardProcessor;
struct WalletProcessor;

impl Processor for CardProcessor {
    fn name(&self) -> &str {
        "card"
    }

    fn fee_minor(&self, amount_minor: u64) -> u64 {
        amount_minor / 50
    }
}

impl Processor for WalletProcessor {
    fn name(&self) -> &str {
        "wallet"
    }

    fn fee_minor(&self, amount_minor: u64) -> u64 {
        amount_minor / 100
    }
}

fn static_quote(processor: &impl Processor, amount_minor: u64) -> u64 {
    processor.fee_minor(amount_minor)
}

fn dynamic_quotes(processors: &[Box<dyn Processor>], amount_minor: u64) {
    for processor in processors {
        println!(
            "{} fee={}",
            processor.name(),
            processor.fee_minor(amount_minor)
        );
    }
}

fn main() {
    let card = CardProcessor;
    println!("static card fee={}", static_quote(&card, 5_000));

    let processors: Vec<Box<dyn Processor>> =
        vec![Box::new(CardProcessor), Box::new(WalletProcessor)];
    dynamic_quotes(&processors, 5_000);
}
