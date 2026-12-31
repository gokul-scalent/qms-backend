package service

import (
	"math/rand"
	"testing"
	"testing/quick"

	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

var stepCloseStatuses = []string{
	commonConstants.STEP_USER_STATUS_COMPLETED,
	commonConstants.STEP_USER_STATUS_REJECTED,
	commonConstants.STEP_USER_STATUS_PENDING,
}

// Feature: deviation-management-workflow, Property 9: Step closes only when every member has completed
// Validates: Requirements 9.3, 9.7
func TestStepShouldClose_Property9_IffNonEmptyAllCompleted(t *testing.T) {
	f := func(picks []uint8) bool {
		statuses := make([]string, len(picks))
		all := len(picks) > 0
		for i, p := range picks {
			// Bias toward COMPLETED so the all-completed case is exercised often.
			if p%4 != 0 {
				statuses[i] = commonConstants.STEP_USER_STATUS_COMPLETED
			} else {
				statuses[i] = stepCloseStatuses[int(p/4)%len(stepCloseStatuses)]
			}
			if statuses[i] != commonConstants.STEP_USER_STATUS_COMPLETED {
				all = false
			}
		}
		return StepShouldClose(statuses) == all
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

// Feature: deviation-management-workflow, Property 9: Step closes only when every member has completed
// Validates: Requirements 9.3, 9.7
func TestStepShouldClose_Property9_ExactlyOneClosingSubmission(t *testing.T) {
	f := func(n uint8, seed int64) bool {
		members := int(n%20) + 1
		statuses := make([]string, members)
		for i := range statuses {
			statuses[i] = commonConstants.STEP_USER_STATUS_PENDING
		}
		order := rand.New(rand.NewSource(seed)).Perm(members)
		closing := 0
		for _, idx := range order {
			statuses[idx] = commonConstants.STEP_USER_STATUS_COMPLETED
			if StepShouldClose(statuses) {
				closing++
			}
		}
		return closing == 1 && StepShouldClose(statuses)
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}
