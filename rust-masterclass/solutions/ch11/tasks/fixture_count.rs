const FIXTURE: &str = include_str!("../examples/fixtures/amounts.txt");

fn main() {
    println!("fixture_values={}", FIXTURE.lines().count());
}
