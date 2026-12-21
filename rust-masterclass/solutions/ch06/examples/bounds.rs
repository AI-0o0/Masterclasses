use std::fmt::Display;

fn print_label(label: impl Display) {
    println!("label={label}");
}

fn largest<T: Copy + PartialOrd>(values: &[T]) -> Option<T> {
    let mut largest = *values.first()?;
    for value in &values[1..] {
        if *value > largest {
            largest = *value;
        }
    }
    Some(largest)
}

fn main() {
    print_label("invoice-204");
    println!("largest={:?}", largest(&[18_u32, 7, 29, 11]));
    println!("empty={:?}", largest::<u32>(&[]));
}
