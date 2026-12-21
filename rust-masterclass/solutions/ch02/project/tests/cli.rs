use std::process::Command;
#[test]
fn prints_sample_quote() {
    let output = Command::new(env!("CARGO_BIN_EXE_pricing-cli"))
        .args(["10000", "500", "800", "25"])
        .output()
        .expect("launch pricing CLI");
    assert!(output.status.success());
    assert_eq!(
        String::from_utf8_lossy(&output.stdout).trim(),
        "subtotal=10000 discount=500 tax=760 fee=25 total=10285"
    );
}
#[test]
fn rejects_bad_rate() {
    let output = Command::new(env!("CARGO_BIN_EXE_pricing-cli"))
        .args(["10000", "10001", "800", "25"])
        .output()
        .expect("launch pricing CLI");
    assert!(!output.status.success());
}
