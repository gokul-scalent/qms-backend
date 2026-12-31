package utils

import (
	"testing"
	"testing/quick"
	"time"
)

// Feature: deviation-management-workflow, Property 14: Date formatting
// Validates: Requirements 17.1, 17.2, 17.4
func TestProperty14_DateFormatting(t *testing.T) {
	ist := istLocation()
	// Instants between 1970-01-01 and roughly year 2200, in seconds plus nanoseconds.
	const maxSecs = int64(230 * 365 * 24 * 3600)

	prop := func(secs int64, nanos int32) bool {
		s := secs % maxSecs
		if s < 0 {
			s = -s
		}
		n := int(nanos % 1_000_000_000)
		if n < 0 {
			n = -n
		}
		in := time.Unix(s, int64(n)).UTC()
		if in.IsZero() {
			return true
		}
		want := in.In(ist)

		d := FormatDateIST(in)
		tm := FormatTimeIST(in)
		if d != want.Format("02 Jan 2006") || tm != want.Format("03:04 PM") {
			return false
		}

		pd, err := time.ParseInLocation("02 Jan 2006", d, ist)
		if err != nil {
			return false
		}
		if pd.Year() != want.Year() || pd.Month() != want.Month() || pd.Day() != want.Day() {
			return false
		}
		pt, err := time.ParseInLocation("03:04 PM", tm, ist)
		if err != nil {
			return false
		}
		return pt.Hour() == want.Hour() && pt.Minute() == want.Minute()
	}

	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

func TestProperty14_ZeroTime(t *testing.T) {
	if got := FormatDateIST(time.Time{}); got != "" {
		t.Fatalf("FormatDateIST(zero) = %q, want empty", got)
	}
	if got := FormatTimeIST(time.Time{}); got != "" {
		t.Fatalf("FormatTimeIST(zero) = %q, want empty", got)
	}
}
