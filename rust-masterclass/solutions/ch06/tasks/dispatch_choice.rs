trait Formatter {
    fn format(&self, amount_minor: u64) -> String;
}

struct Plain;
struct Bracketed;

impl Formatter for Plain {
    fn format(&self, amount_minor: u64) -> String {
        format!("{amount_minor} minor units")
    }
}

impl Formatter for Bracketed {
    fn format(&self, amount_minor: u64) -> String {
        format!("[{amount_minor}]")
    }
}

fn format_all(formatters: &[Box<dyn Formatter>], amount_minor: u64) {
    for formatter in formatters {
        println!("{}", formatter.format(amount_minor));
    }
}

fn main() {
    format_all(&[Box::new(Plain), Box::new(Bracketed)], 240);
}
