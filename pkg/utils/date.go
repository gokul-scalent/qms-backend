package utils

import (
	"sync"
	"time"
)

const (
	istLocationName = "Asia/Kolkata"
	istOffsetSecs   = 5*60*60 + 30*60 // UTC+05:30, used if tzdata is unavailable

	dateLayoutIST = "02 Jan 2006"
	timeLayoutIST = "03:04 PM"

	// financialYearStartMonth is the first month of a financial year.
	// ASSUMED April to March (OQ19); change here only.
	financialYearStartMonth = time.April
)

var (
	istOnce sync.Once
	istLoc  *time.Location
)

// istLocation returns Asia/Kolkata, loaded once. It falls back to a fixed
// UTC+05:30 zone when the tz database is missing.
func istLocation() *time.Location {
	istOnce.Do(func() {
		loc, err := time.LoadLocation(istLocationName)
		if err != nil {
			loc = time.FixedZone("IST", istOffsetSecs)
		}
		istLoc = loc
	})
	return istLoc
}

func ConvertDBDateTimeToHumanReadableIST(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return t.Format("02 Jan 2006, 03:04 PM")
	}

	const displayLayout = "02 Jan 2006, 03:04 PM"
	return t.In(loc).Format(displayLayout)
}

// FormatDateIST formats t as "02 Jan 2006" in Asia/Kolkata. Zero time gives "".
func FormatDateIST(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(istLocation()).Format(dateLayoutIST)
}

// FormatTimeIST formats t as "03:04 PM" in Asia/Kolkata. Zero time gives "".
func FormatTimeIST(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(istLocation()).Format(timeLayoutIST)
}

// FinancialYearIST returns the two-digit financial year label for t, evaluated
// on the Asia/Kolkata calendar date. ASSUMED rule (OQ19): the year runs April to
// March and the label is the year in which it ends (15 Jun 2025 and 15 Feb 2026
// both give 26). This is the single place that defines the rule.
func FinancialYearIST(t time.Time) int {
	ist := t.In(istLocation())
	endYear := ist.Year()
	if ist.Month() >= financialYearStartMonth {
		endYear++
	}
	return endYear % 100
}
