use clap::Parser;

#[derive(Debug, Parser)]
#[command(about = "Summarize a payment file")]
struct Args {
    #[arg(long)]
    input: String,
    #[arg(long, default_value_t = 1000)]
    max_rows: usize,
}

fn main() {
    let args = Args::parse_from(["report", "--input", "payments.csv", "--max-rows", "25"]);
    println!("input={} max_rows={}", args.input, args.max_rows);
}
