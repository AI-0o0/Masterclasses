use std::process::Command;

pub fn render(check_mode: bool) -> String {
    let compiler = Command::new("rustc")
        .arg("--version")
        .output()
        .ok()
        .filter(|output| output.status.success())
        .map(|output| String::from_utf8_lossy(&output.stdout).trim().to_owned())
        .unwrap_or_else(|| "unavailable".to_owned());
    let mut report = format!("edition=2024\ncompiler={compiler}\n");
    if check_mode {
        report.push_str("suggested checks:\ncargo fmt --check\ncargo clippy --all-targets -- -D warnings\ncargo test\n");
    }
    report
}
