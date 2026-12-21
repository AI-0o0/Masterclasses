# Task 1 reference: Repair an aliased order batch

Allocate a result slice and copy the first n IDs after validating the range. That guarantees the caller receives independent backing storage. The standard library's slices.Clone is another option when cloning the complete input. See the ownership patterns in ../project/wordfreq/count.go and the chapter's copy example.
