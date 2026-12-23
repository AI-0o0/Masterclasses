use reporting_cli::{ReportError, load_config};

fn main() {
    let invalid = "currency = \"USD\"\nreport_date = \"2026-02-30\"\n";
    let message = match load_config(invalid) {
        Err(ReportError::InvalidConfig) => "invalid report_date",
        Err(_) => "invalid configuration syntax",
        Ok(_) => "accepted",
    };
    println!("config error: {message}");
}
