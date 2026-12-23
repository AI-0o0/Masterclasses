# Pipeline decisions

Status: tested on Rust 1.100.1 with Tokio 1.44.2.

The fixture format is payment_id,amount_minor, with positive unsigned IDs and
positive signed minor units. Validation is all-or-nothing before tasks start:
a malformed line returns its one-based number; rejected is zero on successful
reports. Each worker result adds one synthetic minor unit using checked_add.
This is an async scheduling exercise, not a money transfer or real fee model.

One worker preserves order. Job and result queues are independently bounded by
capacity. The input string, parsed vector, and final report remain proportional
to input size; this exercise does not claim constant total memory.

The admission loop reserves capacity inside select before sending a value.
Cancellation while reserving does not transfer the row. A one-way watch value
false -> true signals shutdown. Benign false updates retry admission of
the same row; the CLI sends true once. Dropping the last sender also stops admission. Once signalled,
admission stops and accepted work drains within grace. Drain timeout aborts
and joins both tasks and reports accepted count for investigation. Accepted is
not a count of confirmed external effects. There are no external effects here.

A real service needs durable admission, idempotent effects, and a reconciliation
path: aborting an async task cannot reverse a committed external write.
Panic is a JoinError, worker failure preserves its typed error, and timeout
is explicit. The unit-sized computation does not justify spawn_blocking.
