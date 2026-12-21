use log_analyzer::{Severity, analyze_logs};
use std::fs;
use std::process::ExitCode;

fn run() -> Result<(), Box<dyn std::error::Error>> {
    let contents = fs::read_to_string("fixtures/app.log")?;
    let summary = analyze_logs(contents.lines())?;
    for severity in [Severity::Error, Severity::Info, Severity::Warn] {
        if let Some(count) = summary.counts().get(&severity) {
            println!("{}={count}", severity.as_str());
        }
    }
    println!("alerts={}", summary.alerts().join(" | "));
    Ok(())
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("log analysis failed: {error}");
            ExitCode::FAILURE
        }
    }
}
