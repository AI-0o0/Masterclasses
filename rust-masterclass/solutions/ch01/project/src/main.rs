use std::process::ExitCode;
use unit_converter::{celsius_to_fahrenheit, kilometers_to_miles};

fn run(args: &[String]) -> Result<String, String> {
    if args == ["--help"] {
        return Ok("usage: unit-converter <c-to-f|km-to-mi> <number>".to_owned());
    }
    if args.len() != 2 {
        return Err("expected a conversion and one number".to_owned());
    }
    let value: f64 = args[1].parse().map_err(|_| "invalid number".to_owned())?;
    if !value.is_finite() {
        return Err("number must be finite".to_owned());
    }
    match args[0].as_str() {
        "c-to-f" => celsius_to_fahrenheit(value)
            .map(|v| format!("{v:.2} °F"))
            .map_err(|e| format!("{e:?}")),
        "km-to-mi" => kilometers_to_miles(value)
            .map(|v| format!("{v:.2} mi"))
            .map_err(|e| format!("{e:?}")),
        _ => Err("unsupported conversion".to_owned()),
    }
}
fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match run(&args) {
        Ok(output) => {
            println!("{output}");
            ExitCode::SUCCESS
        }
        Err(error) => {
            eprintln!("unit-converter: {error}");
            ExitCode::from(2)
        }
    }
}
