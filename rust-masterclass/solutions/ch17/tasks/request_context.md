# Request context reference

Create a request span at the HTTP boundary with `request_id`, method, and route template fields. Instrument the handler future so fields remain associated across awaits. Record outcome and elapsed time; skip authorization tokens and note bodies.
