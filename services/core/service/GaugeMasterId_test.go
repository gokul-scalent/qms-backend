package service

import (
	"strings"
	"testing"
	"time"
)

func TestBuildGaugePrefix(t *testing.T) {
	tests := []struct {
		name string
		desc string
		want string
	}{
		{"two words", "Vernier Caliper", "VC"},
		{"trailing size token is ignored", "Vernier Caliper 0-150mm", "VC"},
		{"four words", "Plug GaugeMaster Go Nogo", "PGGN"},
		{"more than four words is capped at four", "Plug GaugeMaster Go No Go Extra", "PGGN"},
		{"single word gives two letters", "Micrometer", "MI"},
		{"single letter word", "A", "A"},
		{"non-ASCII single word gives two letters", "Édition", "ÉD"},
		{"non-ASCII words are capped at four letters", "Édition Étalon Écart Épreuve Extra", "ÉÉÉÉ"},
		{"single word skips digits", "A1B", "AB"},
		{"single word with one letter then digits", "A12", "A"},
		{"lower case is upper-cased", "dial indicator", "DI"},
		{"extra whitespace", "  vernier   caliper  ", "VC"},
		{"word starting with digit is skipped", "3D Scanner Probe", "SP"},
		{"only one letter-word among digit words", "123 Caliper 456", "CA"},
		{"empty falls back", "", "G"},
		{"blank falls back", "   ", "G"},
		{"digits only falls back", "123", "G"},
		{"digit words only falls back", "123 456", "G"},
		{"symbols only falls back", "-- //", "G"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildGaugePrefix(tt.desc); got != tt.want {
				t.Fatalf("BuildGaugePrefix(%q) = %q, want %q", tt.desc, got, tt.want)
			}
		})
	}
}

func TestSanitizeIDSegment(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "Vasai", "Vasai"},
		{"spaces removed", "Navi Mumbai", "NaviMumbai"},
		{"slash removed", "A/B", "AB"},
		{"hyphen kept", "EPD-1", "EPD-1"},
		{"dots and punctuation removed", "T.R.F (1)", "TRF1"},
		{"digits kept", "Plant2", "Plant2"},
		{"empty", "", ""},
		{"only symbols", "/ . ,", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeIDSegment(tt.in); got != tt.want {
				t.Fatalf("SanitizeIDSegment(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestBuildGaugeIDStem(t *testing.T) {
	tests := []struct {
		name      string
		plant, bu string
		prefix    string
		want      string
	}{
		{"simple", "Vasai", "TRF", "VC", "R/Vasai/TRF/VC"},
		{"plant and BU are sanitized", "Navi Mumbai", "E/BU 1", "VC", "R/NaviMumbai/EBU1/VC"},
		{"fallback prefix", "Halol", "EPD", "G", "R/Halol/EPD/G"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildGaugeIDStem(tt.plant, tt.bu, tt.prefix); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatGaugeID(t *testing.T) {
	const stem = "R/Vasai/TRF/VC"
	tests := []struct {
		name   string
		serial uint32
		want   string
	}{
		{"first", 1, "R/Vasai/TRF/VC/0001"},
		{"zero", 0, "R/Vasai/TRF/VC/0000"},
		{"two digits", 42, "R/Vasai/TRF/VC/0042"},
		{"max four digits", 9999, "R/Vasai/TRF/VC/9999"},
		{"overflow is not truncated", 10000, "R/Vasai/TRF/VC/10000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatGaugeID(stem, tt.serial); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGaugeIDFitsColumn(t *testing.T) {
	tests := []struct {
		name string
		stem string
		want bool
	}{
		{"empty", "", true},
		{"typical", "R/Vasai/TRF/VC", true},
		{"55 chars is the longest allowed", strings.Repeat("a", 55), true},
		{"56 chars is too long", strings.Repeat("a", 56), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GaugeIDFitsColumn(tt.stem); got != tt.want {
				t.Fatalf("GaugeIDFitsColumn(len %d) = %v, want %v", len(tt.stem), got, tt.want)
			}
			if tt.want {
				if id := FormatGaugeID(tt.stem, 9999); len(id) > 60 {
					t.Fatalf("id %q is %d chars, exceeds 60", id, len(id))
				}
			}
		})
	}
}

func TestAddMonthsClamped(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time {
		return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	}
	tests := []struct {
		name   string
		in     time.Time
		months int
		want   time.Time
	}{
		// month-end clamp
		{"31 Jan + 1 in leap year 2024", d(2024, time.January, 31), 1, d(2024, time.February, 29)},
		{"31 Jan + 1 in non-leap year 2025", d(2025, time.January, 31), 1, d(2025, time.February, 28)},
		{"31 Oct + 6 clamps to 30 Apr", d(2025, time.October, 31), 6, d(2026, time.April, 30)},
		{"31 Dec + 6 clamps to 30 Jun", d(2025, time.December, 31), 6, d(2026, time.June, 30)},
		{"31 Aug + 18 clamps to 28 Feb 2027", d(2025, time.August, 31), 18, d(2027, time.February, 28)},
		{"31 Aug + 18 clamps to 28 Feb 2026 from leap-year start", d(2024, time.August, 31), 18, d(2026, time.February, 28)},
		// leap day
		{"29 Feb 2024 + 12 -> 28 Feb 2025", d(2024, time.February, 29), 12, d(2025, time.February, 28)},
		{"29 Feb 2024 + 24 -> 28 Feb 2026", d(2024, time.February, 29), 24, d(2026, time.February, 28)},
		{"29 Feb 2024 + 3 -> 29 May 2024", d(2024, time.February, 29), 3, d(2024, time.May, 29)},
		{"28 Feb 2025 + 12 -> 28 Feb 2026", d(2025, time.February, 28), 12, d(2026, time.February, 28)},
		{"28 Feb 2023 + 12 -> 28 Feb 2024 (not 29)", d(2023, time.February, 28), 12, d(2024, time.February, 28)},
		// year rollover
		{"15 Nov + 3 rolls into next year", d(2025, time.November, 15), 3, d(2026, time.February, 15)},
		{"1 Dec + 1 rolls into January", d(2025, time.December, 1), 1, d(2026, time.January, 1)},
		{"31 Dec + 12 is 31 Dec next year", d(2025, time.December, 31), 12, d(2026, time.December, 31)},
		// allowed frequencies from one start date
		{"frequency 3", d(2026, time.April, 1), 3, d(2026, time.July, 1)},
		{"frequency 6", d(2026, time.April, 1), 6, d(2026, time.October, 1)},
		{"frequency 12", d(2026, time.April, 1), 12, d(2027, time.April, 1)},
		{"frequency 18", d(2026, time.April, 1), 18, d(2027, time.October, 1)},
		{"frequency 24", d(2026, time.April, 1), 24, d(2028, time.April, 1)},
		// edge
		{"zero months keeps the date", d(2026, time.April, 1), 0, d(2026, time.April, 1)},
		{"time of day is dropped", time.Date(2026, time.April, 1, 15, 30, 0, 0, time.UTC), 1, d(2026, time.May, 1)},
		{
			"non-UTC input is converted to UTC first",
			time.Date(2026, time.January, 31, 22, 0, 0, 0, time.FixedZone("UTC-5", -5*3600)),
			1,
			d(2026, time.March, 1), // 31 Jan 22:00 UTC-5 is 1 Feb 03:00 UTC
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AddMonthsClamped(tt.in, tt.months)
			if !got.Equal(tt.want) || got.Location() != time.UTC {
				t.Fatalf("AddMonthsClamped(%v, %d) = %v, want %v", tt.in, tt.months, got, tt.want)
			}
		})
	}
}
