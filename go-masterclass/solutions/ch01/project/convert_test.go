package main

import "testing"

func TestConvert(t *testing.T) {
	tests := []struct {
		name, mode, input, want string
		wantErr                 string
	}{
		{name: "celsius", mode: "c-to-f", input: "20", want: "20 C = 68 F"},
		{name: "absolute zero", mode: "c-to-f", input: "-273.15", want: "-273.15 C = -459.67 F"},
		{name: "below zero rejected", mode: "c-to-f", input: "-300", wantErr: "temperature is below absolute zero"},
		{name: "kilometers", mode: "km-to-m", input: "1.25", want: "1.25 km = 1250 m"},
		{name: "negative distance", mode: "km-to-m", input: "-1", wantErr: "distance cannot be negative"},
		{name: "too far", mode: "km-to-m", input: "1000001", wantErr: "distance exceeds 1000000 km"},
		{name: "nan", mode: "km-to-m", input: "NaN", wantErr: "value must be a finite number"},
		{name: "infinity", mode: "c-to-f", input: "+Inf", wantErr: "value must be a finite number"},
		{name: "bad number", mode: "km-to-m", input: "one", wantErr: "value must be a finite number"},
		{name: "unknown mode", mode: "usd-to-eur", input: "5", wantErr: "unknown mode \"usd-to-eur\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.mode, tt.input)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("Convert() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("Convert() = %q, want %q", got, tt.want)
			}
		})
	}
}
