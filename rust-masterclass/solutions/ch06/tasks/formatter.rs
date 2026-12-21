use std::fmt::Display;

fn print_receipt_line(description: impl Display, amount_minor: impl Display) {
    println!("{description}: {amount_minor} minor units");
}

fn main() {
    print_receipt_line("invoice-204", 1_275);
}
