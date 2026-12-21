fn main() {
    let values: Vec<u8> = std::env::args()
        .skip(1)
        .map(|arg| arg.parse())
        .collect::<Result<_, _>>()
        .expect("provide byte values");
    let total = values.into_iter().sum::<u8>();
    println!("{total}");
}
