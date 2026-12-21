use std::process::Command;

#[test]
fn check_mode_prints_suggested_commands() {
    let output = Command::new(env!("CARGO_BIN_EXE_toolcheck"))
        .arg("--check")
        .output()
        .expect("toolcheck binary should launch");
    assert!(output.status.success());
    let stdout = String::from_utf8(output.stdout).expect("stdout is UTF-8");
    assert!(stdout.starts_with("edition=2024\ncompiler="));
    assert!(stdout.contains("cargo fmt --check"));
    assert!(stdout.contains("cargo test"));
}

#[test]
fn unknown_argument_fails_clearly() {
    let output = Command::new(env!("CARGO_BIN_EXE_toolcheck"))
        .arg("--mystery")
        .output()
        .expect("toolcheck binary should launch");
    assert!(!output.status.success());
    assert!(String::from_utf8_lossy(&output.stderr).contains("unexpected argument"));
}
