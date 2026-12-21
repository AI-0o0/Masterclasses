# Task 2 reference — Bounded fan-out

Use errgroup.WithContext for sibling cancellation and SetLimit(4) before launching task functions. Capture each account ID and wrap errors with that ID. Write results to distinct map entries under a mutex, or collect indexed results and build the map in one goroutine after the group completes.
