fn main() {
    #[cfg(feature = "strict-mode")]
    println!("validation=strict");

    #[cfg(not(feature = "strict-mode"))]
    println!("validation=standard");
}
