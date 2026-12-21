# Task 2 reference — Reservation failure paths

A fake inventory can return an available quantity or a configured error. Test accepted quantity, insufficient quantity, and dependency failure. Wrap collaborator failures with operation context and assert that errors.Is still finds the original cause.
