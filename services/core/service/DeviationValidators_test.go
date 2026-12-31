package service

import (
	"testing"
	"testing/quick"
	"time"

	"github.com/scalent.io/qms-backend/entity"
)

var (
	validatorsYesNoPool  = []string{"YES", "NO", "", "yes", "MAYBE", " YES", "Y"}
	validatorsRiskPool   = []string{"HIGH", "LOW", "", "high", "MEDIUM", "LOW "}
	validatorsRemarkPool = []string{"fine", "", "   ", "\t\n", " x "}
	validatorsTypePool   = []string{"MITIGATION_PLAN", "PREPARE_CAPA_PLAN", "IMPLEMENT_CAPA_PLAN", "", "OTHER", "mitigation_plan"}
	validatorsStatusPool = []string{"", "PENDING", "IN_PROGRESS", "COMPLETED", "DONE", "pending"}
	validatorsTextPool   = []string{"text", "", "  ", "\t"}
)

func validatorsPick(pool []string, i uint8) string { return pool[int(i)%len(pool)] }

func validatorsOK(pool []string, i uint8, valid ...string) bool {
	v := validatorsPick(pool, i)
	for _, s := range valid {
		if v == s {
			return true
		}
	}
	return false
}

// validatorsOptional returns nil for the "not sent" selector, else a pointer to the pool value.
func validatorsOptional(pool []string, i uint8) *string {
	if int(i)%(len(pool)+1) == len(pool) {
		return nil
	}
	v := validatorsPick(pool, i)
	return &v
}

func validatorsPtrIn(p *string, valid ...string) bool {
	if p == nil {
		return false
	}
	for _, s := range valid {
		if *p == s {
			return true
		}
	}
	return false
}

func validatorsPtrNonBlank(p *string) bool {
	return p != nil && len(trimSpaceForTest(*p)) > 0
}

func trimSpaceForTest(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n') {
		s = s[:len(s)-1]
	}
	return s
}

func validatorsCheck(t *testing.T, f interface{}) {
	t.Helper()
	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

// Feature: deviation-management-workflow, Property 13: Input validators reject every invalid decision
// Validates: Requirements 7.4, 7.5, 8.4, 8.6, 11.4, 11.8, 12.10, 13.1, 13.4
func TestProperty13_ValidateAssessment(t *testing.T) {
	validatorsCheck(t, func(a, b, c, d, e uint8) bool {
		in := entity.CftAssessment{
			IsRequestFeasible:    validatorsOptional(validatorsYesNoPool, a),
			FeasibilityRemark:    validatorsOptional(validatorsRemarkPool, b),
			RiskStatus:           validatorsOptional(validatorsRiskPool, c),
			IsValidationRequired: validatorsOptional(validatorsYesNoPool, d),
			ValidationRemark:     validatorsOptional(validatorsRemarkPool, e),
		}
		want := validatorsPtrIn(in.IsRequestFeasible, "YES", "NO") &&
			validatorsPtrNonBlank(in.FeasibilityRemark) &&
			validatorsPtrIn(in.RiskStatus, "HIGH", "LOW") &&
			validatorsPtrIn(in.IsValidationRequired, "YES", "NO") &&
			validatorsPtrNonBlank(in.ValidationRemark)
		return (ValidateAssessment(in) == nil) == want
	})
}

// Feature: deviation-management-workflow, Property 13: Input validators reject every invalid decision
func TestProperty13_ValidateApproval(t *testing.T) {
	validatorsCheck(t, func(a, b uint8) bool {
		in := entity.ApprovalDecision{
			IsRequestApproved: validatorsPick(validatorsYesNoPool, a),
			Remark:            validatorsPick(validatorsRemarkPool, b),
		}
		want := validatorsOK(validatorsYesNoPool, a, "YES", "NO") && len(trimSpaceForTest(in.Remark)) > 0
		return (ValidateApproval(in) == nil) == want
	})
}

// Feature: deviation-management-workflow, Property 13: Input validators reject every invalid decision
func TestProperty13_ValidateEffectiveness(t *testing.T) {
	validatorsCheck(t, func(a, b uint8) bool {
		in := entity.EffectivenessDecision{
			IsCapaEffective: validatorsPick(validatorsYesNoPool, a),
			Remark:          validatorsPick(validatorsRemarkPool, b),
		}
		want := validatorsOK(validatorsYesNoPool, a, "YES", "NO") && len(trimSpaceForTest(in.Remark)) > 0
		return (ValidateEffectiveness(in) == nil) == want
	})
}

// Feature: deviation-management-workflow, Property 13: Input validators reject every invalid decision
func TestProperty13_ValidateActionPlan(t *testing.T) {
	// 10:00 IST on 2025-06-15 is 04:30 UTC, same calendar day in both zones.
	today := time.Date(2025, 6, 15, 4, 30, 0, 0, time.UTC)
	validatorsCheck(t, func(pt, rc, ap, ru, rd, st uint8, dayOff int8, zero bool) bool {
		off := int(dayOff) % 4 // -3..3 days around today
		in := entity.ActionPlanInput{
			PlanType:                  validatorsPick(validatorsTypePool, pt),
			RootCause:                 validatorsPick(validatorsTextPool, rc),
			ActionPlan:                validatorsPick(validatorsTextPool, ap),
			ResponsibleUserUUID:       validatorsPick(validatorsTextPool, ru),
			ResponsibleDepartmentUUID: validatorsPick(validatorsTextPool, rd),
			TargetDate:                time.Date(2025, 6, 15+off, 0, 0, 0, 0, time.UTC),
			Status:                    validatorsPick(validatorsStatusPool, st),
		}
		if zero {
			in.TargetDate = time.Time{}
		}
		want := validatorsOK(validatorsTypePool, pt, "MITIGATION_PLAN", "PREPARE_CAPA_PLAN", "IMPLEMENT_CAPA_PLAN") &&
			len(trimSpaceForTest(in.RootCause)) > 0 &&
			len(trimSpaceForTest(in.ActionPlan)) > 0 &&
			len(trimSpaceForTest(in.ResponsibleUserUUID)) > 0 &&
			len(trimSpaceForTest(in.ResponsibleDepartmentUUID)) > 0 &&
			!zero && off >= 0 &&
			validatorsOK(validatorsStatusPool, st, "", "PENDING", "IN_PROGRESS", "COMPLETED")
		return (ValidateActionPlan(in, today) == nil) == want
	})
}
