package main

import "testing"

func TestGrade(t *testing.T) {
	tests := []struct {
		name    string
		score   int
		want    string
		wantErr bool
	}{
		{name: "top of A", score: 100, want: "A"},
		{name: "B boundary", score: 80, want: "B"},
		{name: "failing score", score: 59, want: "F"},
		{name: "negative rejected", score: -1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := grade(tt.score)
			if (err != nil) != tt.wantErr {
				t.Fatalf("grade(%d) error = %v, wantErr %t", tt.score, err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("grade(%d) = %q, want %q", tt.score, got, tt.want)
			}
		})
	}
}
