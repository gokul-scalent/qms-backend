package repo

import (
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"testing"
	"testing/quick"
	"time"

	"github.com/scalent.io/qms-backend/entity"
)

var patchForbiddenColumns = []string{"uuid", "created_by", "deviation_request_no", "created_at"}

func patchStr(r *rand.Rand, p float64) *string {
	if r.Float64() >= p {
		return nil
	}
	s := "value-" + string(rune('a'+r.Intn(26)))
	return &s
}

// patchOptStr returns nil, an empty string, or a non-empty string.
func patchOptStr(r *rand.Rand) *string {
	switch r.Intn(3) {
	case 0:
		return nil
	case 1:
		s := ""
		return &s
	}
	return patchStr(r, 1)
}

func patchInt(r *rand.Rand) *int {
	if r.Intn(2) == 0 {
		return nil
	}
	v := r.Intn(50) + 1
	return &v
}

// genValidPatch builds a patch whose required fields are non-blank when sent.
func genValidPatch(r *rand.Rand) entity.DeviationRequestPatch {
	p := entity.DeviationRequestPatch{
		Type:                 patchStr(r, 0.5),
		Description:          patchStr(r, 0.5),
		Criticality:          patchStr(r, 0.5),
		PlantID:              patchInt(r),
		BuID:                 patchInt(r),
		ProductID:            patchInt(r),
		AffectedQuantity:     patchStr(r, 0.5),
		SupplierName:         patchOptStr(r),
		AffectedProcess:      patchOptStr(r),
		RequiredCondition:    patchStr(r, 0.5),
		ActualDeviation:      patchStr(r, 0.5),
		ReasonForRequest:     patchStr(r, 0.5),
		PotentialImpact:      patchStr(r, 0.5),
		ReferenceComment:     patchStr(r, 0.5),
		IsRequestApproved:    patchStr(r, 0.5),
		ApprovalDetails:      patchOptStr(r),
		IsCapaEffective:      patchStr(r, 0.5),
		EffectivenessRemarks: patchOptStr(r),
		PartNo:               patchStr(r, 0.5),
		SerialNo:             patchStr(r, 0.5),
	}
	if r.Intn(2) == 0 {
		v := time.Time{} // zero value must still be written
		if r.Intn(2) == 0 {
			v = time.Date(2025, 1, 1+r.Intn(28), 0, 0, 0, 0, time.UTC)
		}
		p.ValidityTill = &v
	}
	return p
}

// expectedColumns lists the columns a valid patch must write, derived independently of changedColumns.
func expectedColumns(p entity.DeviationRequestPatch, cur deviationLockedRow) []string {
	var cols []string
	add := func(present bool, c string) {
		if present {
			cols = append(cols, c)
		}
	}
	add(p.Type != nil, "type")
	add(p.Description != nil, "description")
	add(p.Criticality != nil, "criticality")
	add(p.PlantID != nil && *p.PlantID != cur.PlantID, "plant_id") // unchanged plant is a no-op (R6.10)
	add(p.BuID != nil && *p.BuID != cur.BuID, "bu_id")
	add(p.ProductID != nil, "product_id")
	add(p.AffectedQuantity != nil, "affected_quantity")
	add(p.SupplierName != nil, "supplier_name")
	add(p.ValidityTill != nil, "validity_till")
	add(p.AffectedProcess != nil, "affected_process")
	add(p.RequiredCondition != nil, "required_condition")
	add(p.ActualDeviation != nil, "actual_deviation")
	add(p.ReasonForRequest != nil, "reason_for_request")
	add(p.PotentialImpact != nil, "potential_impact")
	add(p.ReferenceComment != nil, "reference_comment")
	add(p.IsRequestApproved != nil, "is_request_approved")
	add(p.ApprovalDetails != nil, "approval_details")
	add(p.IsCapaEffective != nil, "is_capa_effective")
	add(p.EffectivenessRemarks != nil, "effectiveness_remarks")
	sort.Strings(cols)
	return cols
}

func columnNames(fragments []string) []string {
	names := make([]string, len(fragments))
	for i, f := range fragments {
		names[i] = strings.TrimSuffix(f, "=?")
	}
	sort.Strings(names)
	return names
}

// Feature: deviation-management-workflow, Property 5: Pointer semantics of update
// Validates: Requirements 1.13, 6.9, 6.14, 6.15
func TestChangedColumns_Property5_PointerSemantics(t *testing.T) {
	cur := deviationLockedRow{ID: 1, Status: "DRAFT", PlantID: 3, BuID: 4}
	cfg := &quick.Config{MaxCount: 100}

	t.Run("columns written are exactly the non-nil fields", func(t *testing.T) {
		prop := func(seed int64) bool {
			r := rand.New(rand.NewSource(seed))
			p := genValidPatch(r)
			// Sometimes reuse the stored plant/BU to exercise the no-op rule.
			if r.Intn(4) == 0 && p.PlantID != nil {
				v := cur.PlantID
				p.PlantID = &v
			}
			cols, args, errResp := changedColumns(p, cur)
			if errResp != nil || len(cols) != len(args) {
				return false
			}
			got, want := columnNames(cols), expectedColumns(p, cur)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				return false
			}
			for _, c := range got {
				for _, f := range patchForbiddenColumns {
					if c == f {
						return false
					}
				}
				if c == "part_no" || c == "serial_no" || c == "status" || c == "updated_by" {
					return false
				}
			}
			return true
		}
		if err := quick.Check(prop, cfg); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("blank required field returns 400 and writes nothing", func(t *testing.T) {
		prop := func(seed int64) bool {
			r := rand.New(rand.NewSource(seed))
			p := genValidPatch(r)
			blank := []string{"", "   ", "\t\n"}[r.Intn(3)]
			setters := []func(){
				func() { p.Type = &blank },
				func() { p.Description = &blank },
				func() { p.Criticality = &blank },
				func() { p.AffectedQuantity = &blank },
				func() { p.RequiredCondition = &blank },
				func() { p.ActualDeviation = &blank },
				func() { p.ReasonForRequest = &blank },
				func() { p.PotentialImpact = &blank },
				func() { p.ReferenceComment = &blank },
				func() { p.IsRequestApproved = &blank },
				func() { p.IsCapaEffective = &blank },
				func() { zero := 0; p.PlantID = &zero },
				func() { neg := -1; p.BuID = &neg },
				func() { zero := 0; p.ProductID = &zero },
			}
			setters[r.Intn(len(setters))]()
			cols, args, errResp := changedColumns(p, cur)
			return errResp != nil && errResp.StatusCode() == http.StatusBadRequest && len(cols) == 0 && len(args) == 0
		}
		if err := quick.Check(prop, cfg); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("optional fields with empty or zero values are written", func(t *testing.T) {
		prop := func(seed int64) bool {
			r := rand.New(rand.NewSource(seed))
			empty := ""
			zeroTime := time.Time{}
			p := entity.DeviationRequestPatch{}
			if r.Intn(2) == 0 {
				p.SupplierName = &empty
			}
			if r.Intn(2) == 0 {
				p.AffectedProcess = &empty
			}
			if r.Intn(2) == 0 {
				p.ApprovalDetails = &empty
			}
			if r.Intn(2) == 0 {
				p.EffectivenessRemarks = &empty
			}
			if r.Intn(2) == 0 {
				p.ValidityTill = &zeroTime
			}
			cols, args, errResp := changedColumns(p, cur)
			if errResp != nil || len(cols) != len(args) {
				return false
			}
			return strings.Join(columnNames(cols), ",") == strings.Join(expectedColumns(p, cur), ",")
		}
		if err := quick.Check(prop, cfg); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("empty patch writes nothing", func(t *testing.T) {
		cols, args, errResp := changedColumns(entity.DeviationRequestPatch{}, cur)
		if errResp != nil || len(cols) != 0 || len(args) != 0 {
			t.Fatalf("got cols=%v args=%v err=%v", cols, args, errResp)
		}
	})
}
