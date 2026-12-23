# Glossary

Each term is defined once here. Chapter links should point to this page with the matching anchor. Definitions are short; the relevant chapter develops the reasoning and failure cases. Entries will be added as coverage is authored.

## A

### ADR (architecture decision record) <a id="architecture-decision-record-adr"></a>
A short record of a consequential design choice, its context, alternatives, consequences and reconsideration trigger. See [How to Approach System Design](chapters/part1-foundations/00-how-to-approach-system-design.md).

### Availability
The fraction of a stated time window or eligible requests for which a service meets a defined success criterion. Availability needs a measurement definition and observation window. See [Availability and Reliability Math](chapters/part1-foundations/03-availability-and-reliability-math.md).

## C

### Common-cause failure
A single event or shared dependency that can make multiple supposedly redundant components unavailable together. See [Availability and Reliability Math](chapters/part1-foundations/03-availability-and-reliability-math.md).

## B

### Bandwidth
The rate at which bytes or bits cross a specified boundary, such as a network link. State the direction and whether the unit is bytes/s or bits/s. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).

## F

### Fan-out
One logical request starting work against multiple downstream calls or partitions. If all branches are required, the slowest required branch can determine completion time. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).

## F

### Functional requirement <a id="functional-requirement"></a>
A statement of behavior or capability the system must provide.

## N

### Non-functional requirement <a id="non-functional-requirement"></a>
A quality target or constraint on system behavior, such as latency, durability, availability or privacy. It should be measurable where possible.

## E

### Error budget <a id="error-budget"></a>
The allowed amount of unreliability implied by an SLO over its measurement window. It is a planning signal, not a reserve of harmless failures.

## L

### Latency
Elapsed time from a defined operation start to its completion, including the measurement boundary and units.

### Little's Law <a id="littles-law"></a>
For a stable system over a suitable observation interval, average work in the system equals average arrival rate multiplied by average time in the system: L = λW. Keep the boundary and units consistent. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).

## M

### MTBF (mean time between failures)
For a repairable system, the average operating interval between failures over a specified population and observation method. It is not a guarantee that the next failure will occur after that duration. See [Availability and Reliability Math](chapters/part1-foundations/03-availability-and-reliability-math.md).

### MTTR (mean time to repair)
The average duration to restore service after a failure under a stated measurement boundary. State whether detection, diagnosis, failover, and recovery are included. See [Availability and Reliability Math](chapters/part1-foundations/03-availability-and-reliability-math.md).

## P

### Percentile latency
A latency quantile over a stated population and time window. For example, p99 is a threshold met by 99% of observations in that population; it does not describe the slowest 1% or guarantee a future request. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).

## Q

### Queue utilization
The ratio of offered arrival rate to service capacity under a stated model. As utilization approaches capacity, waiting time can rise sharply; utilization alone does not give a latency guarantee. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).

## R

### Reliability
The probability that a system performs its required function without failure for a stated interval and under stated conditions. Reliability over an interval is distinct from availability, which can include restoration after failure. See [Availability and Reliability Math](chapters/part1-foundations/03-availability-and-reliability-math.md).

## S

### Saturation
A state where a constrained resource has little or no ability to absorb additional offered work without growing queues, rejecting work, or reducing service quality. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).

### SLI (service-level indicator) <a id="service-level-indicator-sli"></a>
A measured quantity describing a user-relevant aspect of service behavior, such as successful requests over eligible requests.

### SLA (service-level agreement) <a id="service-level-agreement-sla"></a>
An agreement with users or customers that may specify service targets and remedies. Its exact meaning depends on the contract.

### SLO (service-level objective) <a id="service-level-objective-slo"></a>
A target for an SLI over a stated measurement window, such as the fraction of eligible requests that succeed within a latency threshold.

## T

### Throughput
The amount of completed work per unit time at a stated system boundary. Throughput may be requests/s, records/s, or another workload-specific unit; it is distinct from bytes/s of bandwidth. See [Performance Fundamentals](chapters/part1-foundations/02-performance-fundamentals.md).
