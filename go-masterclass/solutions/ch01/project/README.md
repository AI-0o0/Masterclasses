# Unit converter reference

This reference matches the Chapter 01 project tree. It supports c-to-f and km-to-m, rejects invalid/non-finite input, and keeps process exit behavior in main. Conversion logic is callable and testable without a terminal.

~~~bash
go run . c-to-f 20
go run . km-to-m 1.25
go test ./...
~~~

~~~text
20 C = 68 F
1.25 km = 1250 m
~~~

Formatting rounds display to two decimal places and removes trailing zeroes. It does not preserve arbitrary decimal input precision; this is a display rule, not a storage model for money.
