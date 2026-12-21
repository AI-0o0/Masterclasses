# Task 3 reference: Payment strategy selection

Define PaymentMethod with only the operation that the charge workflow calls. Card and bank-transfer values implement that method implicitly. The workflow accepts the interface and returns a concrete Receipt, with no type switch. The complete strategy examples are in ../project/payments/methods.go and ../project/payments/simulator.go.
