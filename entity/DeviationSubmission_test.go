package entity

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
	"testing/quick"

	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

// submissionInput is a generated request plus drawing count.
type submissionInput struct {
	Req          DeviationRequest
	DrawingCount int
}

func pick(r *rand.Rand, opts []string) string { return opts[r.Intn(len(opts))] }

// Generate builds requests whose fields are each valid, empty, blank or invalid with useful probability.
func (submissionInput) Generate(r *rand.Rand, _ int) reflect.Value {
	text := func() string { return pick(r, []string{"", "  ", "\t", "abc", "x y", "12"}) }
	var in submissionInput
	d := &in.Req
	d.Type = pick(r, []string{"", "BOGUS",
		commonConstants.DEVIATION_TYPE_DESIGN, commonConstants.DEVIATION_TYPE_SUPPLIER,
		commonConstants.DEVIATION_TYPE_RAW_MATERIAL, commonConstants.DEVIATION_TYPE_PROCESS,
		commonConstants.DEVIATION_TYPE_OTHER})
	d.Criticality = pick(r, []string{"", "BOGUS",
		commonConstants.DEVIATION_CRITICALITY_CRITICAL, commonConstants.DEVIATION_CRITICALITY_NON_CRITICAL})
	d.Description = text()
	d.AffectedQuantity = text()
	d.RequiredCondition = text()
	d.ActualDeviation = text()
	d.ReasonForRequest = text()
	d.PotentialImpact = text()
	d.ReferenceComment = text()
	partNo := text()
	d.Product.PartNo = &partNo
	d.Product.ProductSerialNo = text()
	if r.Intn(2) == 0 {
		d.Plant.ID = r.Intn(5) + 1
	} else if r.Intn(2) == 0 {
		d.Plant.UUID = "plant-uuid"
	}
	if r.Intn(2) == 0 {
		d.Product.ID = r.Intn(5) + 1
	} else if r.Intn(2) == 0 {
		d.Product.UUID = "product-uuid"
	}
	d.BuID = r.Intn(3)
	in.DrawingCount = r.Intn(7) - 2
	return reflect.ValueOf(in)
}

func blank(s string) bool {
	for _, c := range s {
		if c != ' ' && c != '\t' {
			return false
		}
	}
	return true
}

// expectedFields recomputes the failing field names independently of the implementation.
func expectedFields(in submissionInput) []string {
	d := in.Req
	var want []string
	add := func(cond bool, f string) {
		if cond {
			want = append(want, f)
		}
	}
	validType := map[string]bool{
		commonConstants.DEVIATION_TYPE_DESIGN: true, commonConstants.DEVIATION_TYPE_SUPPLIER: true,
		commonConstants.DEVIATION_TYPE_RAW_MATERIAL: true, commonConstants.DEVIATION_TYPE_PROCESS: true,
		commonConstants.DEVIATION_TYPE_OTHER: true,
	}
	add(!validType[d.Type], commonConstants.DEVIATION_FIELD_TYPE)
	add(blank(d.Description), commonConstants.DEVIATION_FIELD_DESCRIPTION)
	add(d.Plant.ID == 0 && d.Plant.UUID == "", commonConstants.DEVIATION_FIELD_PLANT)
	add(d.BuID == 0, commonConstants.DEVIATION_FIELD_BUSINESS_UNIT)
	add(d.Criticality != commonConstants.DEVIATION_CRITICALITY_CRITICAL &&
		d.Criticality != commonConstants.DEVIATION_CRITICALITY_NON_CRITICAL, commonConstants.DEVIATION_FIELD_CRITICALITY)
	add(d.Product.ID == 0 && d.Product.UUID == "", commonConstants.DEVIATION_FIELD_PRODUCT)
	add(d.Product.PartNo == nil || blank(*d.Product.PartNo), commonConstants.DEVIATION_FIELD_PART_NO)
	add(blank(d.Product.ProductSerialNo), commonConstants.DEVIATION_FIELD_SERIAL_NO)
	add(blank(d.AffectedQuantity), commonConstants.DEVIATION_FIELD_AFFECTED_QUANTITY)
	add(blank(d.RequiredCondition), commonConstants.DEVIATION_FIELD_REQUIRED_CONDITION)
	add(blank(d.ActualDeviation), commonConstants.DEVIATION_FIELD_ACTUAL_DEVIATION)
	add(blank(d.ReasonForRequest), commonConstants.DEVIATION_FIELD_REASON)
	add(blank(d.PotentialImpact), commonConstants.DEVIATION_FIELD_POTENTIAL_IMPACT)
	add(blank(d.ReferenceComment), commonConstants.DEVIATION_FIELD_REFERENCE_COMMENT)
	add(in.DrawingCount <= 0, commonConstants.DEVIATION_FIELD_DRAWING)
	sort.Strings(want)
	return want
}

// Feature: deviation-management-workflow, Property 4: Submission completeness
// **Validates: Requirements 1.4, 1.5, 2.3**
func TestProperty4_SubmissionCompleteness(t *testing.T) {
	prop := func(in submissionInput) bool {
		errs := in.Req.SubmissionErrors(in.DrawingCount)
		got := make([]string, 0, len(errs))
		for _, e := range errs {
			got = append(got, e.Field)
		}
		sort.Strings(got)
		want := expectedFields(in)
		if len(got) == 0 && len(want) == 0 {
			return true
		}
		return reflect.DeepEqual(got, want)
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Error(err)
	}
}

// A fully valid request with one drawing is accepted (guards the "no errors" branch of the property).
func TestSubmissionErrors_ValidRequestAccepted(t *testing.T) {
	d := DeviationRequest{
		Type: commonConstants.DEVIATION_TYPE_DESIGN, Description: "d", Criticality: commonConstants.DEVIATION_CRITICALITY_CRITICAL,
		BuID: 1, AffectedQuantity: "5", RequiredCondition: "r", ActualDeviation: "a", ReasonForRequest: "x",
		PotentialImpact: "p", ReferenceComment: "c",
	}
	d.Plant.ID = 1
	d.Product.ID = 1
	partNo := "P1"
	d.Product.PartNo = &partNo
	d.Product.ProductSerialNo = "S1"
	if errs := d.SubmissionErrors(1); len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
}
