# Task 1 reference — Bounded stream import

Configure Scanner.Buffer for the maximum permitted line token and use a separate total-byte policy if the full import also needs a hard cap. Select on context cancellation around downstream sends. Preserve the line number as each record is parsed and wrap parse failures with that number.
