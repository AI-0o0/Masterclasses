# Task 2 reference: Collect validation errors

Check every independent field, append each failure to a []error, and return errors.Join(problems...). Each field error can be a *ValidationError whose Unwrap method exposes ErrInvalidExpense. This lets errors.Is classify the combined failure and errors.As retrieve structured field details. See Expense.Validate in ../project/expense/expense.go.
