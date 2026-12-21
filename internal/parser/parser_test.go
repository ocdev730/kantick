package parser

import "testing"

func TestParseDuration(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		// Basic single-unit
		{"minutes only", "30m", 1800, false},
		{"hours only", "2h", 7200, false},
		{"days only", "1d", 28800, false},

		// Combined
		{"hours and minutes", "2h 30m", 9000, false},
		{"days and hours", "1d 4h", 43200, false},
		{"full combination", "1d 2h 30m", 37800, false},

		// Decimal hours
		{"decimal hours", "1.5h", 5400, false},
		{"decimal with minutes", "1.5h 30m", 7200, false},
		{"zero decimal", "0.5h", 1800, false},

		// Zero and edge values
		{"zero minutes", "0m", 0, false},
		{"zero hours", "0h", 0, false},
		{"zero days", "0d", 0, false},
		{"large value", "100h", 360000, false},
		{"large days", "30d", 864000, false},
		{"overflow hours", "999999999999h", 0, true},
		{"overflow days", "9999999999d", 0, true},

		// Whitespace tolerance
		{"leading spaces", "  2h", 7200, false},
		{"trailing spaces", "30m  ", 1800, false},
		{"multiple spaces", "2h   30m", 9000, false},

		// Error cases
		{"empty string", "", 0, true},
		{"spaces only", "   ", 0, true},
		{"invalid suffix", "2x", 0, true},
		{"garbage", "abc", 0, true},
		{"garbage after valid", "2h abc", 0, true},
		{"negative number", "-2h", 0, true},

		// Using "min" suffix variant
		{"min suffix", "90min", 5400, false},
		{"hours and min suffix", "1h 30min", 5400, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDuration(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseDuration(%q) error = %v, wantErr = %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseDuration(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
