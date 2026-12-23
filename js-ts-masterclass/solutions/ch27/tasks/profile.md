# Task: capture and interpret a CPU profile

Run the service with Node's CPU profiler, execute the slow report once, stop cleanly, then identify the hottest function in the generated profile. Record the filename and explain why moving CPU-bound work to worker_threads helps the event loop but does not make the work cheaper.

Difficulty: Medium.
