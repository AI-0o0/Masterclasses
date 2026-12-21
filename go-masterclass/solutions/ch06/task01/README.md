# Task 1 reference: Classify expense failures

Declare ErrInvalidExpense for domain validation and preserve os.ErrNotExist from file opening when adding storage context. A caller should use errors.Is on the wrapped error. The reference project tests both categories in ../project/expense/expense_test.go.
