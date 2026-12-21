fn main() {
    #[cfg(feature = "strict-mode")]
    let mode = "strict";

    #[cfg(not(feature = "strict-mode"))]
    let mode = "standard";

    println!("mode={mode}");
}
