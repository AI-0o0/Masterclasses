# Task 3 reference: Preserve a wrapping chain

At each abstraction boundary, use %w when the caller should still inspect the cause. The reference CSV loader wraps open errors, record-number context, and ParseInt errors; the command wraps the load operation. The tests verify errors.Is(err, os.ErrNotExist) and errors.As(err, *strconv.NumError) after those wrappers. See ../project/expense/store.go and ../project/expense/expense_test.go.
