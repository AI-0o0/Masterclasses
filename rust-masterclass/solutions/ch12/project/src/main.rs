use local_fixture_checker::check_fixture_urls;
use std::error::Error;

const URLS: &str = include_str!("../fixtures/urls.txt");
const AVAILABLE: &str = include_str!("../fixtures/available.txt");

fn main() -> Result<(), Box<dyn Error>> {
    let urls = URLS.lines().map(str::to_owned).collect::<Vec<_>>();
    let available = AVAILABLE.lines().map(str::to_owned).collect::<Vec<_>>();
    let records = check_fixture_urls(&urls, &available, 2)?;
    let available_count = records
        .iter()
        .filter(|record| record.status == local_fixture_checker::CheckStatus::Available)
        .count();
    println!("checked={} available={available_count}", records.len());
    Ok(())
}
