package currency

import "testing"

func BenchmarkParse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := Parse(USD, "125000.75"); err != nil {
			b.Skip("implement Parse before benchmarking")
		}
	}
}
