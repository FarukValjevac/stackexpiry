package detect

import "testing"

func TestPinned(t *testing.T) {
	tests := []struct{ value, want string }{
		{"20", "20"}, {"v20.11.0\n", "20.11.0"}, {" 3.11.4 ", "3.11.4"}, // surrounding space is trimmed
		{"lts/iron", ""}, {"lts/*", ""}, {"node", ""}, {"system", ""}, {"", ""}, {"20.x", ""},
	}
	for _, tt := range tests {
		if got := Pinned(tt.value); got != tt.want {
			t.Errorf("Pinned(%q) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestLowest(t *testing.T) {
	for constraint, want := range map[string]string{
		">=18":               "18",
		">=18 <23":           "18",
		"^20.1.0":            "20.1.0",
		"~18.17":             "18.17",
		"^16.14 || >=18":     "16.14",
		">=20 || ^18.17":     "18.17",
		"18.x":               "18",
		"18.x || 20.x":       "18",
		"18 - 20":            "18",
		"v20":                "20",
		"<22":                "",
		"*":                  "",
		"":                   "",
		">=3.10":             "3.10",
		">=3.9,<4":           "3.9",
		"~=3.11":             "3.11",
		"==3.12.*":           "3.12",
		">=3.8, !=3.9.0":     "3.8",
		"<4, >=3.10":         "3.10",
		">= 3.10":            "3.10",
		"3.9 || 3.10 || 3.8": "3.8",
	} {
		if got := Lowest(constraint); got != want {
			t.Errorf("Lowest(%q) = %q, want %q", constraint, got, want)
		}
	}
}
