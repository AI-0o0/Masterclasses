# Task 3 reference — Remove the import cycle

Move parcel calculation into shipping and let cmd/shipquote import shipping. The shipping package receives values and returns a quote and error; it never imports cmd or prints. This makes the command a delivery adapter and the domain package reusable. The chapter project's package test demonstrates the boundary.
