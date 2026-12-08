package report

import (
	"bytes"
	"testing"
	"time"

	"github.com/FarukValjevac/stackexpiry/internal/match"
)

func TestWindow(t *testing.T) {
	until := time.Date(2027, 12, 6, 0, 0, 0, 0, time.UTC)
	ended := match.Result{Cycle: "18", EOL: date("2025-04-30")}
	soon := match.Result{Cycle: "20", EOL: date("2027-12-06")} // on the last day of the window
	far := match.Result{Cycle: "24", EOL: date("2028-04-30")}
	noDate := match.Result{Cycle: "26"}
	unknown := match.Result{Note: "no Node.js release cycle matches 99"}

	shown, later := Window([]match.Result{ended, far, soon, noDate, unknown}, until)
	if len(shown) != 3 || shown[0] != ended || shown[1] != soon || shown[2] != unknown {
		t.Errorf("shown = %v, want ended, soon, unknown in order", shown)
	}
	if len(later) != 2 || later[0] != far || later[1] != noDate {
		t.Errorf("later = %v, want far, noDate", later)
	}
}

func TestDue(t *testing.T) {
	for _, tt := range []struct {
		name    string
		results []match.Result
		want    bool
	}{
		{"none", nil, false},
		{"unknown only", []match.Result{{Note: "no match"}}, false},
		{"no date only", []match.Result{{Cycle: "26"}}, false},
		{"one dated", []match.Result{{Note: "no match"}, {Cycle: "18", EOL: date("2025-04-30")}}, true},
	} {
		if got := Due(tt.results); got != tt.want {
			t.Errorf("%s: Due = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestLater(t *testing.T) {
	until := time.Date(2027, 12, 6, 0, 0, 0, 0, time.UTC)
	for later, want := range map[int]string{
		0: "",
		1: "\n1 more version ends after 2027-12-06 or has no end date announced; --lookahead all lists them.\n",
		3: "\n3 more versions end after 2027-12-06 or have no end date announced; --lookahead all lists them.\n",
	} {
		var out bytes.Buffer
		if err := Later(&out, later, until); err != nil || out.String() != want {
			t.Errorf("Later(%d) = %q, %v; want %q", later, out.String(), err, want)
		}
	}
}
