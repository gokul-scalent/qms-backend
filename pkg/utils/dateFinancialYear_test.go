package utils

import (
	"testing"
	"testing/quick"
	"time"
)

// Years are limited to 2000..2098 so the two-digit label does not wrap at the
// century boundary, which would break the monotonicity check.
const (
	fyTestMinYear = 2000
	fyTestYears   = 99
)

// Feature: deviation-management-workflow, Property 3: Financial year follows the IST date
// Validates: Requirements 4.1
func TestFinancialYearIST_Property_FollowsISTDate(t *testing.T) {
	ist := istLocation()
	cfg := &quick.Config{MaxCount: 100}

	// Depends only on the IST calendar date: any two times of day on the same
	// IST date give the same value, and it matches the April-to-March rule.
	sameDate := func(yOff uint8, m uint8, d uint8, secA, secB uint32) bool {
		year := fyTestMinYear + int(yOff)%fyTestYears
		month := time.Month(int(m)%12 + 1)
		day := int(d)%28 + 1
		a := time.Date(year, month, day, 0, 0, 0, 0, ist).Add(time.Duration(secA%86400) * time.Second)
		b := time.Date(year, month, day, 0, 0, 0, 0, ist).Add(time.Duration(secB%86400) * time.Second)
		end := year
		if month >= time.April {
			end++
		}
		return FinancialYearIST(a) == FinancialYearIST(b) && FinancialYearIST(a) == end%100
	}
	if err := quick.Check(sameDate, cfg); err != nil {
		t.Errorf("depends only on IST date: %v", err)
	}

	// Non-decreasing in the instant.
	span := int64(fyTestYears-1) * 366 * 86400
	base := time.Date(fyTestMinYear, time.January, 1, 0, 0, 0, 0, ist).Unix()
	monotonic := func(x, y uint32) bool {
		a := base + int64(x)%span
		b := base + int64(y)%span
		if a > b {
			a, b = b, a
		}
		return FinancialYearIST(time.Unix(a, 0)) <= FinancialYearIST(time.Unix(b, 0))
	}
	if err := quick.Check(monotonic, cfg); err != nil {
		t.Errorf("non-decreasing: %v", err)
	}

	// Changes exactly at 00:00 IST on 1 April.
	boundary := func(yOff uint8, nanos uint32) bool {
		year := fyTestMinYear + int(yOff)%(fyTestYears-1)
		start := time.Date(year, time.April, 1, 0, 0, 0, 0, ist)
		before := start.Add(-time.Duration(nanos%1e9+1) * time.Nanosecond)
		return FinancialYearIST(before) == year%100 &&
			FinancialYearIST(start) == (year+1)%100 &&
			FinancialYearIST(start.Add(time.Duration(nanos%1e9))) == (year+1)%100
	}
	if err := quick.Check(boundary, cfg); err != nil {
		t.Errorf("changes at 00:00 IST on 1 April: %v", err)
	}
}
