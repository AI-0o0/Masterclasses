fn main() {
    let architecture = if cfg!(target_pointer_width = "64") {
        "64-bit"
    } else {
        "32-bit"
    };
    println!("pointer_width={architecture}");
}
