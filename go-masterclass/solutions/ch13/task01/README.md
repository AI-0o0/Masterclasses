# Task 1 reference — Bounded strict request decoding

Use http.MaxBytesReader before constructing a JSON decoder. Enable DisallowUnknownFields, decode exactly one value, and map MaxBytesError to 413 while other syntax/shape failures become 400. Validate required strings and positive integer-cent amounts after decoding.
