# Query review reference

Bind tenant and title as values, and put `tenant_id = $1 AND title = $2` in the query. Verify a request for tenant 41 cannot read a matching title owned by tenant 42. For list/detail APIs, batch related rows or join them instead of issuing one query per result.
