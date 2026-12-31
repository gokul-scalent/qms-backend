package entity

// CftCandidate is one candidate row for the Cross Functional Team of a deviation request.
// A user can appear more than once when they belong to several departments.
type CftCandidate struct {
	UserID       int
	DepartmentID int
}

// DedupeCFT returns one row per distinct user. [ASSUMED, OQ 3] When a user has several rows,
// the one with the lowest DepartmentID is kept (the first seen on a tie). Users keep the order
// in which they first appear in rows. The input slice is not modified.
// It is a pure function so both the service and the repo can use it.
func DedupeCFT(rows []CftCandidate) []CftCandidate {
	out := make([]CftCandidate, 0, len(rows))
	pos := make(map[int]int, len(rows))
	for _, r := range rows {
		i, seen := pos[r.UserID]
		if !seen {
			pos[r.UserID] = len(out)
			out = append(out, r)
			continue
		}
		if r.DepartmentID < out[i].DepartmentID {
			out[i] = r
		}
	}
	return out
}
