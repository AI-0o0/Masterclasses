# Task 2 reference: Write a payment receipt adapter

Accept io.Writer because the operation only needs Write. Format the reference and integer cents with fmt.Fprintf and return its error. Test with strings.Builder and a small fake whose Write method returns an error. The reference project demonstrates injectable writers in main and deterministic receipt output in payments.
