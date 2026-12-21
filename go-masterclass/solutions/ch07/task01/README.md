# Task 1 reference — Public API review

Keep Service, Local, Express, and QuoteCents exported because callers need to select a service and request a quote. Keep the rate table, unit conversion, and overflow helper private. A package named shipping_test can only use exported names, which is the right check for the public contract. The project reference includes that external test.
