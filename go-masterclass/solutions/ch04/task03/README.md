# Task 3 reference: Receiver method sets

A value-receiver method belongs to both T and *T method sets. A pointer-receiver method belongs to *T, not T. An addressable variable of type T can still call the pointer method because the compiler inserts an address operation for that call. To make the interface distinction observable, define a tiny interface requiring the pointer method: *T satisfies it, while T does not. The Inventory reference keeps methods consistently on pointer receivers for Catalog mutations and value receivers for Item snapshots.
