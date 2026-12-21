# Task 2 reference — Stoppable channel pipeline

Pass a context to the producer. Select on context cancellation before receiving source work and while sending downstream. The producer owns and closes the output channel. The consumer can stop early without leaving the producer blocked on a send.
