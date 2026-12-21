# Event-loop lag task

Use performance.now to compare a timer's target time with its actual callback time while a synchronous busy loop blocks the main thread. Record thresholds rather than machine-specific exact durations.
