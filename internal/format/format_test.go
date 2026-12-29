package format

import "testing"

func TestDurationIsRoundedToSomethingReadable(t *testing.T) {
	for seconds, want := range map[uint64]string{
		9:         "a few seconds",
		42:        "40 seconds",
		59:        "1 minute",
		95:        "2 minutes",
		59 * 60:   "59 minutes",
		90 * 60:   "1.5 hours",
		1000 * 60: "17 hours",
	} {
		if got := Duration(seconds); got != want {
			t.Errorf("%d seconds: got %q, want %q", seconds, got, want)
		}
	}
}
