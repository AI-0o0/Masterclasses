# Reporting decisions

The CSV header is validated before rows are deserialized. Currency, positive minor-unit amounts, and RFC3339 timestamps are checked before aggregation. The report date is an explicit civil date from TOML; it is not inferred from the machine timezone. `time::Date` parses a calendar date, while `OffsetDateTime` preserves an input instant and offset.

The output is pretty JSON with stable field order from the struct declaration. Invalid email addresses are counted because they are a report-quality warning; malformed CSV, currency, amounts, and timestamps are hard errors. The regex is compiled once per report call in this teaching project; a longer-lived service should store it in application state.
