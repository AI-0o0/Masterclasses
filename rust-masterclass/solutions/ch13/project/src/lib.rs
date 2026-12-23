//! A bounded producer/worker/sink pipeline.
//!
//! Shutdown stops admission, drains accepted work, and joins every task.
//! Cancellation is cooperative; no money-moving side effects occur here.
use std::{error::Error, fmt, time::Duration};
use tokio::{
    sync::{mpsc, watch},
    task::JoinError,
};

#[derive(Clone, Copy, Debug)]
pub struct PipelineConfig {
    pub capacity: usize,
    pub grace: Duration,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct Receipt {
    pub sequence: usize,
    pub payment_id: u64,
    pub amount_minor: i64,
}

#[derive(Debug, Eq, PartialEq)]
pub struct PipelineReport {
    pub receipts: Vec<Receipt>,
    pub rejected: usize,
    pub stopped: bool,
}

#[derive(Debug)]
pub enum PipelineError {
    ZeroCapacity,
    ZeroGrace,
    Malformed { line: usize },
    Overflow { line: usize },
    ChannelClosed,
    Task(JoinError),
    DrainTimeout { accepted: usize },
}

impl fmt::Display for PipelineError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::ZeroCapacity => write!(f, "capacity must be positive"),
            Self::ZeroGrace => write!(f, "grace period must be positive"),
            Self::Malformed { line } => write!(f, "malformed payment at line {line}"),
            Self::Overflow { line } => write!(f, "fee overflow at line {line}"),
            Self::ChannelClosed => write!(f, "pipeline channel closed unexpectedly"),
            Self::Task(error) => write!(f, "pipeline task failed: {error}"),
            Self::DrainTimeout { accepted } => write!(
                f,
                "drain timed out: {accepted} accepted items require review"
            ),
        }
    }
}

impl Error for PipelineError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::Task(error) => Some(error),
            _ => None,
        }
    }
}

fn parse(input: &str) -> Result<Vec<Receipt>, PipelineError> {
    input
        .lines()
        .enumerate()
        .map(|(index, row)| {
            let line = index + 1;
            let (id, amount) = row
                .split_once(',')
                .ok_or(PipelineError::Malformed { line })?;
            let payment_id = id
                .parse::<u64>()
                .map_err(|_| PipelineError::Malformed { line })?;
            let amount_minor = amount
                .parse::<i64>()
                .map_err(|_| PipelineError::Malformed { line })?;
            if payment_id == 0 || amount_minor <= 0 {
                return Err(PipelineError::Malformed { line });
            }
            Ok(Receipt {
                sequence: index,
                payment_id,
                amount_minor,
            })
        })
        .collect()
}

/// Reject invalid input before any task starts; charge a synthetic one-unit fee.
/// The caller owns the shutdown sender. Dropping it also requests shutdown.
/// The in-memory input and report are finite but proportional to fixture size;
/// channel capacity bounds queued messages, not these two collections.
pub async fn process_lines(
    input: &str,
    config: PipelineConfig,
    mut shutdown: watch::Receiver<bool>,
) -> Result<PipelineReport, PipelineError> {
    if config.capacity == 0 {
        return Err(PipelineError::ZeroCapacity);
    }
    if config.grace.is_zero() {
        return Err(PipelineError::ZeroGrace);
    }
    let rows = parse(input)?;
    if *shutdown.borrow() {
        return Ok(PipelineReport {
            receipts: vec![],
            rejected: 0,
            stopped: true,
        });
    }

    let (sender, mut receiver) = mpsc::channel::<Receipt>(config.capacity);
    let (results, mut output) = mpsc::channel(config.capacity);
    let worker = tokio::spawn(async move {
        while let Some(mut receipt) = receiver.recv().await {
            receipt.amount_minor =
                receipt
                    .amount_minor
                    .checked_add(1)
                    .ok_or(PipelineError::Overflow {
                        line: receipt.sequence + 1,
                    })?;
            results
                .send(receipt)
                .await
                .map_err(|_| PipelineError::ChannelClosed)?;
        }
        Ok::<(), PipelineError>(())
    });
    let sink = tokio::spawn(async move {
        let mut receipts = Vec::new();
        while let Some(receipt) = output.recv().await {
            receipts.push(receipt);
        }
        receipts
    });

    let _tasks = AbortOnDrop([worker.abort_handle(), sink.abort_handle()]);
    let mut accepted = 0;
    let mut stopped = false;
    'admission: for row in rows {
        loop {
            // Reserving retains ownership of row if a watch update wins.
            tokio::select! {
                biased;
                changed = shutdown.changed() => {
                    if changed.is_err() || *shutdown.borrow() {
                        stopped = true;
                        break 'admission;
                    }
                    // Retry the SAME row after a benign false update.
                }
                permit = sender.reserve() => {
                    match permit {
                        Ok(permit) => { permit.send(row); accepted += 1; }
                        Err(_) => break 'admission,
                    }
                    break;
                }
            }
        }
    }
    drop(sender);
    drain_tasks(worker, sink, config.grace, accepted, stopped).await
}

// Cancel spawned tasks if the caller drops process_lines, even before draining.
struct AbortOnDrop([tokio::task::AbortHandle; 2]);
impl Drop for AbortOnDrop {
    fn drop(&mut self) {
        for handle in &self.0 {
            handle.abort();
        }
    }
}

async fn drain_tasks(
    worker: tokio::task::JoinHandle<Result<(), PipelineError>>,
    sink: tokio::task::JoinHandle<Vec<Receipt>>,
    grace: Duration,
    accepted: usize,
    stopped: bool,
) -> Result<PipelineReport, PipelineError> {
    let guard = AbortOnDrop([worker.abort_handle(), sink.abort_handle()]);
    // join! remembers a completed handle. Re-awaiting a raw completed JoinHandle
    // after timeout would panic; continue polling this SAME combined future.
    let joined = async { tokio::join!(worker, sink) };
    tokio::pin!(joined);
    match tokio::time::timeout(grace, &mut joined).await {
        Ok((work, receipts)) => {
            work.map_err(PipelineError::Task)??;
            let receipts = receipts.map_err(PipelineError::Task)?;
            Ok(PipelineReport {
                receipts,
                rejected: 0,
                stopped,
            })
        }
        Err(_) => {
            for handle in &guard.0 {
                handle.abort();
            }
            let _ = joined.await;
            Err(PipelineError::DrainTimeout { accepted })
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test(start_paused = true)]
    async fn timeout_after_worker_completion_still_joins_sink() {
        let worker = tokio::spawn(async { Ok(()) });
        let sink = tokio::spawn(std::future::pending::<Vec<Receipt>>());
        let abort = sink.abort_handle();
        let result = drain_tasks(worker, sink, Duration::from_secs(1), 3, true).await;
        assert!(matches!(
            result,
            Err(PipelineError::DrainTimeout { accepted: 3 })
        ));
        assert!(abort.is_finished());
    }
}
