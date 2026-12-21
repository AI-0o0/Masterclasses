use filesystem_tree::{NodeKind, add_directory, add_file, child_names, parent_name, path, root};
use std::process::ExitCode;

fn run() -> Result<(), Box<dyn std::error::Error>> {
    let workspace = root("workspace")?;
    let reports = add_directory(&workspace, "reports")?;
    let daily = add_file(&reports, "daily.csv", 640)?;
    let NodeKind::File { size_bytes } = daily.borrow().kind() else {
        return Err("expected file node".into());
    };
    println!("tree_children={:?}", child_names(&workspace));
    println!(
        "file_path={} parent={} size_bytes={}",
        path(&daily),
        parent_name(&daily).unwrap_or_else(|| "gone".to_owned()),
        size_bytes
    );
    Ok(())
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("tree build failed: {error}");
            ExitCode::FAILURE
        }
    }
}
