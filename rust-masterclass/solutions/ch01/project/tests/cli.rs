use std::process::Command;
#[test]
fn cli_prints_converted_value() {
    let output = Command::new(env!("CARGO_BIN_EXE_unit-converter"))
        .args(["c-to-f", "20"])
        .output()
        .expect("launch binary");
    assert!(output.status.success());
    assert_eq!(String::from_utf8_lossy(&output.stdout).trim(), "68.00 °F");
}
#[test]
fn invalid_value_fails_without_panic() {
    let output = Command::new(env!("CARGO_BIN_EXE_unit-converter"))
        .args(["km-to-mi", "NaN"])
        .output()
        .expect("launch binary");
    assert!(!output.status.success());
}
