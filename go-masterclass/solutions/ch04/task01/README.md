# Task 1 reference: Validate a stock item

Use a StockItem with private fields when only package methods should mutate it. Validate trimmed SKU and name, positive integer cents, and nonnegative quantity in NewStockItem. Return an error identifying the violated field. The Inventory Manager implements this pattern in NewItem at ../project/inventory/item.go.
