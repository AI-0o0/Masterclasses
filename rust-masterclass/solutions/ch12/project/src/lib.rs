use std::collections::{BTreeSet, VecDeque};
use std::error::Error;
use std::fmt;
use std::sync::{Arc, Mutex, mpsc};
use std::thread;

#[derive(Clone, Debug, Eq, PartialEq)]
pub enum CheckStatus {
    Available,
    MissingFixture,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct CheckRecord {
    pub position: usize,
    pub url: String,
    pub status: CheckStatus,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum CheckError {
    ZeroWorkers,
    QueuePoisoned,
    WorkerPanicked,
    MissingResult,
}

impl fmt::Display for CheckError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        let message = match self {
            Self::ZeroWorkers => "worker count must be positive",
            Self::QueuePoisoned => "job queue mutex was poisoned",
            Self::WorkerPanicked => "a checker worker panicked",
            Self::MissingResult => "a job did not produce a result",
        };
        formatter.write_str(message)
    }
}
impl Error for CheckError {}

pub fn check_fixture_urls(
    urls: &[String],
    available: &[String],
    worker_limit: usize,
) -> Result<Vec<CheckRecord>, CheckError> {
    if worker_limit == 0 {
        return Err(CheckError::ZeroWorkers);
    }
    let jobs = Arc::new(Mutex::new(
        urls.iter().cloned().enumerate().collect::<VecDeque<_>>(),
    ));
    let known = Arc::new(available.iter().cloned().collect::<BTreeSet<_>>());
    let (sender, receiver) = mpsc::channel();
    let mut handles = Vec::new();
    for _ in 0..worker_limit.min(urls.len()) {
        let jobs = Arc::clone(&jobs);
        let known = Arc::clone(&known);
        let sender = sender.clone();
        handles.push(thread::spawn(move || {
            loop {
                let next = match jobs.lock() {
                    Ok(mut queue) => queue.pop_front(),
                    Err(_) => {
                        let _ = sender.send(Err(CheckError::QueuePoisoned));
                        return;
                    }
                };
                let Some((position, url)) = next else {
                    return;
                };
                let status = if known.contains(&url) {
                    CheckStatus::Available
                } else {
                    CheckStatus::MissingFixture
                };
                if sender
                    .send(Ok(CheckRecord {
                        position,
                        url,
                        status,
                    }))
                    .is_err()
                {
                    return;
                }
            }
        }));
    }
    drop(sender);
    let mut records = Vec::with_capacity(urls.len());
    for record in receiver {
        records.push(record?);
    }
    for handle in handles {
        if handle.join().is_err() {
            return Err(CheckError::WorkerPanicked);
        }
    }
    if records.len() != urls.len() {
        return Err(CheckError::MissingResult);
    }
    records.sort_by_key(|record| record.position);
    Ok(records)
}

#[cfg(test)]
mod tests {
    use super::{CheckError, CheckStatus, check_fixture_urls};
    #[test]
    fn checks_local_fixtures() {
        let urls = vec!["/health".to_owned(), "/ready".to_owned()];
        let available = vec!["/health".to_owned()];
        let result = check_fixture_urls(&urls, &available, 2).expect("workers should complete");
        assert_eq!(result[0].status, CheckStatus::Available);
        assert_eq!(result[1].status, CheckStatus::MissingFixture);
    }
    #[test]
    fn preserves_input_order() {
        let urls = vec![
            "/third".to_owned(),
            "/first".to_owned(),
            "/second".to_owned(),
        ];
        let result = check_fixture_urls(&urls, &urls, 3).expect("workers should complete");
        assert_eq!(
            result
                .iter()
                .map(|record| record.url.as_str())
                .collect::<Vec<_>>(),
            ["/third", "/first", "/second"]
        );
    }
    #[test]
    fn rejects_zero_workers() {
        assert_eq!(
            check_fixture_urls(&[], &[], 0),
            Err(CheckError::ZeroWorkers)
        );
    }
}
