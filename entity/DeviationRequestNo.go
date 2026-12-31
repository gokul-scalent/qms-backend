package entity

import "fmt"

// FormatDeviationRequestNo builds the request number DEV/{BU}/FY{FY}/{SEQ}.
// The sequence is zero-padded to at least three digits; larger values are not truncated.
// It is a pure function so both the service and the repo can use it.
func FormatDeviationRequestNo(buCode string, fy, seq int) string {
	return fmt.Sprintf("DEV/%s/FY%d/%03d", buCode, fy, seq)
}

// DeviationSubmission is the outcome of a committed submission.
type DeviationSubmission struct {
	UUID               string
	DeviationRequestNo string
	// CftUserIDs are the CFT users assigned to Step 2, for the review emails sent after commit.
	CftUserIDs []int
}
