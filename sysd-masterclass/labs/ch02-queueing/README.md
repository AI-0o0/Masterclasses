# Unit 02 queueing lab

This standard-library lab demonstrates Little’s Law, the M/M/1 mean system-time formula, and a bounded-queue burst. All inputs and outputs are deterministic; no random seed is needed.

## Run

Run these commands from this lab directory (`labs/ch02-queueing`):

```sh
python3 -m unittest discover -s tests -v
python3 main.py
```

The repository check diffs program output against [expected-output.txt](expected-output.txt).

## Models and limits

Little’s Law uses average arrival rate multiplied by average time for the same stable boundary. The M/M/1 formula uses W = 1/(μ − λ), with Poisson arrivals, independent exponential service times, one work-conserving server, FCFS service, and arrival rate below service rate. These assumptions are deliberately narrow.

The bounded-queue example processes fixed arrival batches at discrete ticks. It admits up to a fixed queue capacity, then serves a fixed number per tick. An arrival batch is not a real-time arrival distribution, and the lab does not represent multiple workers, priorities, variable service, dependencies, retries, or production tail latency. It shows that finite queues need an explicit overload outcome; it is not a capacity benchmark.
