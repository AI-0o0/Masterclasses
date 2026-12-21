# Inventory Manager reference

Commands are whitespace separated and product names are one token. Stock cannot become negative.

~~~text
add MUG-7 mug 1599 4
adjust MUG-7 -1
show MUG-7
list
quit
~~~

Run it with go run . and type the commands. Automated checks use go test ./.... The catalog stores private Item values and returns snapshots, so callers cannot mutate an item behind the stock invariant.
