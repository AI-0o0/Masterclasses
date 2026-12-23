# Closed consumer timeline

1. Producer owns item 3; the capacity-two channel is full.
2. send(3) is polled, returns Pending, and retains item 3 inside its future.
3. The consumer is dropped. Its queued items are dropped and the channel closes.
4. The producer is woken; send returns SendError containing item 3.
5. The producer records failure and exits; the supervisor awaits its JoinHandle.

A successful send only proves the item entered the queue. It proves neither a
worker result nor a committed payment. For durable processing, persist admission
and an idempotency identifier. Log synthetic job ID and failure category, never
payment secrets. Test closure by dropping the receiver and asserting send errors.

In the project, reserve precedes synchronous permit.send. Shutdown before reserve
completes leaves the item unaccepted; shutdown after permit.send drains it. Check
both sides of that boundary. Status: Tokio behavior written, unverified here.
