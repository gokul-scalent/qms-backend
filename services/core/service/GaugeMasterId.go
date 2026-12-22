package service

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

const (
	// gaugeIDRoot is the fixed first segment of every GaugeMaster ID.
	gaugeIDRoot = "R"
	// gaugePrefixMaxLetters caps the Gauge_Prefix length (assumption A1).
	gaugePrefixMaxLetters = 4
	// gaugePrefixSingleWordLetters is the prefix length for a one-word description.
	gaugePrefixSingleWordLetters = 2
	// gaugePrefixFallback is used when the description has no letters.
	gaugePrefixFallback = "G"
)

// BuildGaugePrefix derives the Gauge_Prefix from the gauge description (A1):
// the upper-case first letters of the words that start with a letter, at most
// four. A description with a single such word gives that word's first two
// letters. A description with no such word gives "G".
func BuildGaugePrefix(desc string) string {
	var words [][]rune
	for _, w := range strings.Fields(desc) {
		runes := []rune(w)
		if unicode.IsLetter(runes[0]) {
			words = append(words, runes)
		}
	}

	switch len(words) {
	case 0:
		return gaugePrefixFallback
	case 1:
		var b strings.Builder
		letters := 0 // count letters (runes), not bytes, so non-ASCII works
		for _, r := range words[0] {
			if !unicode.IsLetter(r) {
				continue
			}
			b.WriteRune(unicode.ToUpper(r))
			letters++
			if letters >= gaugePrefixSingleWordLetters {
				break
			}
		}
		return b.String()
	}

	var b strings.Builder
	for i, w := range words {
		if i >= gaugePrefixMaxLetters {
			break
		}
		b.WriteRune(unicode.ToUpper(w[0]))
	}
	return b.String()
}

// SanitizeIDSegment keeps letters, digits and '-' and drops everything else
// (spaces, '/', punctuation), so the segment is safe inside a GaugeMaster ID.
func SanitizeIDSegment(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// BuildGaugeIDStem returns the GaugeMaster ID stem "R/<plant>/<BU code>/<prefix>",
// for example "R/Vasai/TRF/VC". The plant name and BU code are sanitized.
func BuildGaugeIDStem(plantName, buCode, prefix string) string {
	return strings.Join([]string{
		gaugeIDRoot,
		SanitizeIDSegment(plantName),
		SanitizeIDSegment(buCode),
		prefix,
	}, "/")
}

// FormatGaugeID appends the zero-padded serial to the stem, for example
// "R/Vasai/TRF/VC/0001". A serial wider than the pad width is not truncated.
func FormatGaugeID(stem string, serial uint32) string {
	return fmt.Sprintf("%s/%0*d", stem, commonConstants.GaugeIDSerialDigits, serial)
}

// GaugeIDFitsColumn reports whether the stem plus "/" and a serial of the
// standard width fits in gauge_master.gauge_id (Requirement 3.6).
func GaugeIDFitsColumn(stem string) bool {
	return len(stem)+1+commonConstants.GaugeIDSerialDigits <= commonConstants.GaugeIDMaxLength
}

// AddMonthsClamped adds months to t and clamps the day to the last day of the
// target month (31 Jan + 1 month = 28 or 29 Feb). time.AddDate is not used
// because it overflows into the following month. The result is a UTC date at
// midnight.
func AddMonthsClamped(t time.Time, months int) time.Time {
	t = t.UTC()
	total := t.Year()*12 + int(t.Month()) - 1 + months
	year, month := total/12, time.Month(total%12+1)
	// Day 0 of the next month is the last day of the target month.
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := t.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
