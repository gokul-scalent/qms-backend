package service

import (
	"math/rand"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

var devNumberPattern = regexp.MustCompile(`^DEV/([A-Z0-9]+)/FY(\d{2})/(\d{3,})$`)

// devNumberInput is a generated (bu, fy, seq) triple.
type devNumberInput struct {
	BU  string
	FY  int
	Seq int
}

// Generate implements quick.Generator: non-empty alphanumeric BU, two-digit FY, seq >= 1.
func (devNumberInput) Generate(r *rand.Rand, _ int) reflect.Value {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 1+r.Intn(8))
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return reflect.ValueOf(devNumberInput{
		BU:  string(b),
		FY:  10 + r.Intn(90),
		Seq: 1 + r.Intn(100000),
	})
}

// devNumberParse parses DEV/{bu}/FY{fy}/{seq} back into its parts.
func devNumberParse(s string) (string, int, int, bool) {
	m := devNumberPattern.FindStringSubmatch(s)
	if m == nil {
		return "", 0, 0, false
	}
	fy, err := strconv.Atoi(m[2])
	if err != nil {
		return "", 0, 0, false
	}
	seq, err := strconv.Atoi(m[3])
	if err != nil {
		return "", 0, 0, false
	}
	return m[1], fy, seq, true
}

// Feature: deviation-management-workflow, Property 1: Request number round trip
// Validates: Requirements 4.1
func TestFormatDeviationRequestNo_RoundTrip(t *testing.T) {
	prop := func(in devNumberInput) bool {
		s := FormatDeviationRequestNo(in.BU, in.FY, in.Seq)
		bu, fy, seq, ok := devNumberParse(s)
		if !ok || bu != in.BU || fy != in.FY || seq != in.Seq {
			return false
		}
		if !strings.HasPrefix(s, "DEV/"+in.BU+"/FY"+strconv.Itoa(in.FY)+"/") {
			return false
		}
		digits := s[strings.LastIndex(s, "/")+1:]
		if len(digits) < 3 {
			return false
		}
		if in.Seq < 100 && len(digits) != 3 {
			return false
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Error(err)
	}
}

func TestFormatDeviationRequestNo_Examples(t *testing.T) {
	tests := []struct {
		name string
		bu   string
		fy   int
		seq  int
		want string
	}{
		{"single digit seq", "RPG", 26, 1, "DEV/RPG/FY26/001"},
		{"two digit seq", "RPG", 26, 42, "DEV/RPG/FY26/042"},
		{"three digit seq", "RPG", 26, 999, "DEV/RPG/FY26/999"},
		{"four digit seq not truncated", "RPG", 26, 1000, "DEV/RPG/FY26/1000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatDeviationRequestNo(tt.bu, tt.fy, tt.seq); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
