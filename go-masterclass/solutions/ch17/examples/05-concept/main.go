package main

import (
	"fmt"
	"time"
)

type Breaker struct {
	failures  int
	openUntil time.Time
	probing   bool
}

func (b *Breaker) Allow(now time.Time) bool {
	if b.openUntil.IsZero() {
		return true
	}
	if now.Before(b.openUntil) || b.probing {
		return false
	}
	b.probing = true
	return true
}
func (b *Breaker) Result(now time.Time, success bool) {
	if success {
		*b = Breaker{}
		return
	}
	b.failures++
	if b.probing || b.failures >= 3 {
		b.probing = false
		b.openUntil = now.Add(time.Second)
	}
}
func main() {
	now := time.Unix(0, 0)
	b := &Breaker{}
	for range 3 {
		b.Result(now, false)
	}
	fmt.Printf("during_cooldown=%t probe=%t\n", b.Allow(now), b.Allow(now.Add(2*time.Second)))
}
