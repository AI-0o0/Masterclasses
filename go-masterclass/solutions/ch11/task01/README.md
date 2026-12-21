# Task 1 reference — Amount parser boundaries

Use a table of named inputs and check ParseInt errors separately from accepted values. Include the int64 maximum and one decimal above it. For category behavior, assert errors.Is against ErrInvalidAmount rather than comparing full error wording.
