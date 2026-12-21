# Event emitter and middleware pipeline

This project implements a small synchronous emitter and middleware chain. Listener removal is explicit. Emission iterates a snapshot, so adding/removing listeners during an event affects the next emission.
