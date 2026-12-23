# Task: middleware error ordering

Add a route that calls next with an Error("quota"), then prove that ordinary middleware registered after the route is skipped while four-argument error middleware still runs.

Difficulty: Medium.
