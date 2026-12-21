mod report;

use std::error::Error;

fn main() {
    if let Err(error) = run() {
        eprintln!("toolcheck: {error}");
        std::process::exit(2);
    }
}

fn run() -> Result<(), Box<dyn Error>> {
    let check_mode = std::env::args().skip(1).try_fold(false, |seen, arg| {
        if arg == "--check" && !seen {
            Ok(true)
        } else {
            Err(format!("unexpected argument: {arg}"))
        }
    })?;
    print!("{}", report::render(check_mode));
    Ok(())
}
