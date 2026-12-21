package temperature

import "testing"

func TestFahrenheit(t *testing.T) {
	if got := Fahrenheit(20); got != 68 {
		t.Fatalf("got %g, want 68", got)
	}
}
