# Cycle refactoring answer

Extract event names and dependency-neutral value types into a small module imported by both sides. Keep domain operations independent from event adapters, then inject an adapter into the application service for a one-way dependency.
