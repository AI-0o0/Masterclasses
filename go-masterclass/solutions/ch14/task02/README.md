# Task 2 reference: remove the N+1 query

Use one grouped query. The LEFT JOIN preserves notes with zero comments, and the final ID tie-breaker makes the order stable.

```sql
SELECT n.id, n.title, n.updated_at, COUNT(c.id) AS comment_count
FROM notes AS n
LEFT JOIN comments AS c ON c.note_id = n.id
WHERE n.owner_id = $1
GROUP BY n.id, n.title, n.updated_at
ORDER BY n.updated_at DESC, n.id DESC
LIMIT $2;
```

Bind the owner ID and page size as parameters. An index on `notes(owner_id, updated_at DESC, id DESC)` helps the filter and order; index `comments(note_id)` for the join. Verify the plan with realistic data before claiming a performance improvement.
