use clap::Parser;
use reporting_cli::{build_report, load_config, parse_rows, read_input, report_json};
use std::{
    error::Error,
    fs::File,
    io::{BufReader, BufWriter, Write},
    path::PathBuf,
};

#[derive(Debug, Parser)]
#[command(name = "reporting-cli", about = "Build a deterministic order report")]
struct Args {
    #[arg(long)]
    input: PathBuf,
    #[arg(long)]
    config: PathBuf,
}

fn main() -> Result<(), Box<dyn Error>> {
    let args = Args::parse();
    let config = load_config(&read_input(&args.config)?)?;
    let input = File::open(&args.input)?;
    let rows = parse_rows(BufReader::new(input), &config.currency)?;
    let report = build_report(&rows, &config)?;
    tracing::info!(rows = report.rows, "report built");
    let stdout = std::io::stdout();
    let mut output = BufWriter::new(stdout.lock());
    writeln!(output, "{}", report_json(&report)?)?;
    output.flush()?;
    Ok(())
}
