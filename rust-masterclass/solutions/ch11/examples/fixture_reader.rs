const FIXTURE: &str = include_str!("fixtures/amounts.txt");

fn main() {
    let count = FIXTURE.lines().count();
    println!("fixture_rows={count}");
}
