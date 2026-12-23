# Failure timeline reference

A transaction inserts the note and then fails before commit. The transaction is dropped, PostgreSQL rolls back the uncommitted insert, and a fresh read sees no row. The integration test should assert both the returned error and absence of the row from another connection.
