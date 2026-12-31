package service

import (
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

// cftDedupeRows is a quick.Generator producing candidate lists with small ID ranges,
// so that repeated users are common.
type cftDedupeRows []CftCandidate

// Generate implements quick.Generator.
func (cftDedupeRows) Generate(r *rand.Rand, size int) reflect.Value {
	n := r.Intn(size%30 + 1)
	rows := make(cftDedupeRows, n)
	for i := range rows {
		rows[i] = CftCandidate{UserID: r.Intn(8) + 1, DepartmentID: r.Intn(6) + 1}
	}
	return reflect.ValueOf(rows)
}

// Feature: deviation-management-workflow, Property 12: CFT selection yields one row per user
// **Validates: Requirements 5.2, 5.3, 5.4, 5.5**
func TestProperty12_DedupeCFT_OneRowPerUser(t *testing.T) {
	prop := func(in cftDedupeRows) bool {
		orig := append([]CftCandidate(nil), in...)
		out := DedupeCFT(in)

		// input not mutated
		if len(in) != len(orig) {
			return false
		}
		for i := range in {
			if in[i] != orig[i] {
				return false
			}
		}

		// expected lowest department per distinct user
		want := map[int]int{}
		for _, r := range orig {
			if d, ok := want[r.UserID]; !ok || r.DepartmentID < d {
				want[r.UserID] = r.DepartmentID
			}
		}
		if len(out) != len(want) {
			return false
		}
		seen := map[int]bool{}
		for _, r := range out {
			if seen[r.UserID] {
				return false
			}
			seen[r.UserID] = true
			if d, ok := want[r.UserID]; !ok || d != r.DepartmentID {
				return false
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

func TestDedupeCFT_EmptyInEmptyOut(t *testing.T) {
	for name, in := range map[string][]CftCandidate{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			if out := DedupeCFT(in); len(out) != 0 {
				t.Fatalf("expected empty result, got %v", out)
			}
		})
	}
}
