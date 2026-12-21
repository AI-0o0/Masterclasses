# Task 1 reference — Parallel shipment checks

Associate each work item with its input index. Workers can finish in any order, but one collector writes results to the assigned slot or the caller sorts by index. Do not let concurrent workers append to one slice without protecting it.
