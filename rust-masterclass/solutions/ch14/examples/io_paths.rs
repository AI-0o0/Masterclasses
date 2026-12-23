use std::{
    env, fs,
    io::{BufRead, BufReader, BufWriter, Write},
    path::PathBuf,
};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let mut writer = BufWriter::new(Vec::new());
    writeln!(writer, "order=ord-9")?;
    writeln!(writer, "amount_minor=500")?;
    let buffered = writer.into_inner()?;

    let report_path = PathBuf::from("reports").join("daily.txt");
    let temp_path = env::temp_dir().join(format!(
        "rust-masterclass-{}-report.txt",
        std::process::id()
    ));
    fs::write(&temp_path, &buffered)?;
    let file = fs::File::open(&temp_path)?;
    let reader = BufReader::new(file);
    let rows = reader.lines().collect::<Result<Vec<_>, _>>()?;
    fs::remove_file(temp_path)?;
    println!(
        "buffered_rows={} extension={} cwd_available={}",
        rows.len(),
        report_path
            .extension()
            .is_some_and(|extension| extension == "txt"),
        env::current_dir().is_ok()
    );
    Ok(())
}
