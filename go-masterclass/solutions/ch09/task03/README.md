# Task 3 reference — Race repair

Protect a balance read-modify-write with one mutex held across the complete transition. A WaitGroup only ensures the test waits; it does not serialize updates. Run the test with -race and also assert the expected final balance to catch lost updates.
