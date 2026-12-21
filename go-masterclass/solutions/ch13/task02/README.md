# Task 2 reference — Request ID middleware

Generate or validate one bounded request ID at the outer middleware boundary, set X-Request-ID, and put it in context under an unexported key type. A downstream handler reads the same context value for logs. Tests should verify header and handler observation together.
