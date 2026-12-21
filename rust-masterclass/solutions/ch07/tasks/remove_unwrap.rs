fn selected_description<'a>(rows: &'a [&'a str], index: usize) -> Result<&'a str, &'static str> {
    rows.get(index)
        .copied()
        .ok_or("no transaction at that index")
}

fn main() {
    let rows = ["invoice-204"];
    match selected_description(&rows, 1) {
        Ok(description) => println!("selected={description}"),
        Err(error) => println!("selection failed: {error}"),
    }
}
