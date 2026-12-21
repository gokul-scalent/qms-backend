package utils

import (
	"time"
)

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
