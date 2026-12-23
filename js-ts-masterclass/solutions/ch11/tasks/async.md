# Task: deterministic retry test

Test an operation that throws twice and then returns a value. Inject a sleep function that appends requested delays to an array. Assert the attempt count, value, and delay sequence without using real timers.
