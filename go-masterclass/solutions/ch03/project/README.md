# Word-Frequency CLI reference

The command tokenizes Unicode letters and digits, lowercases tokens, and treats all other runes as separators. A token longer than 4096 UTF-8 bytes is an error. Input is consumed incrementally. Ties sort alphabetically.

~~~bash
printf 'Pay café PAY' | go run .
printf 'beta alpha beta gamma alpha' | go run .
printf 'beta alpha beta alpha' | go run . -top 1
go test ./...
~~~

Expected first report:

~~~text
WORD COUNT
pay 2
café 1
~~~

Expected second report has alpha 2, beta 2, gamma 1 because equal counts sort by word.
