use local_fixture_checker::{CheckStatus, check_fixture_urls};

#[test]
fn reports_local_fixture_availability() {
    let urls = vec!["/health".to_owned(), "/ready".to_owned()];
    let available = vec!["/health".to_owned()];
    let records = check_fixture_urls(&urls, &available, 2).expect("check should complete");
    assert_eq!(records[0].status, CheckStatus::Available);
    assert_eq!(records[1].status, CheckStatus::MissingFixture);
}
