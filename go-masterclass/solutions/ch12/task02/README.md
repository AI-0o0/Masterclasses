# Task 2 reference — Strict JSON decoder

Decode into a request struct with DisallowUnknownFields. Decode a second value and require io.EOF so trailing JSON is rejected. Use a pointer or explicit presence field when the distinction between missing and numeric zero matters. Keep amount as int64 minor units.
