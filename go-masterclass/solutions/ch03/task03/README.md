# Task 3 reference: Unicode word statistics

Range over the input as runes. Append Unicode letters and digits to the current token, flush at separators and EOF, lowercase the completed token, and increment a map. Sort rows before returning. The reference implementation is AddReader and SortedResults in ../project/wordfreq/count.go.
