# Task 2 reference: Optional restock limit

One clear representation is a maximum value plus a boolean such as hasMaximum. This distinguishes no cap from a configured cap of zero without exposing a pointer. In CanRestock, reject a negative delta first, check current + delta against the maximum without mutating current, and guard addition overflow before adding. A pointer-to-int alternative must be copied on construction and never returned directly, or callers can mutate the limit behind the model.
