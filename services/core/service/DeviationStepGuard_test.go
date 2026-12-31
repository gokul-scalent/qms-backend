package service

import (
	"testing"
	"testing/quick"

	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

var stepGuardReqStatuses = []string{
	commonConstants.DEVIATION_REQUEST_STATUS_DRAFT,
	commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED,
	commonConstants.DEVIATION_REQUEST_STATUS_ACCEPTED,
	commonConstants.DEVIATION_REQUEST_STATUS_REJECTED,
	"UNKNOWN",
}

var stepGuardStepStatuses = []string{
	commonConstants.STEP_STATUS_PENDING,
	commonConstants.STEP_STATUS_IN_PROGRESS,
	commonConstants.STEP_STATUS_COMPLETED,
	commonConstants.STEP_STATUS_REJECTED,
	"UNKNOWN",
}

var stepGuardUserStatuses = []string{
	commonConstants.STEP_USER_STATUS_PENDING,
	commonConstants.STEP_USER_STATUS_IN_PROGRESS,
	commonConstants.STEP_USER_STATUS_COMPLETED,
	commonConstants.STEP_USER_STATUS_REJECTED,
	"UNKNOWN",
}

// Feature: deviation-management-workflow, Property 8: Write guard follows request, step and user status
// **Validates: Requirements 7.3, 8.9, 9.8, 11.3, 12.4, 13.7, 18.4, 18.5, 18.6, 18.7**
func TestProperty8_WriteGuardFollowsStatuses(t *testing.T) {
	prop := func(r, s, u uint8) bool {
		req := stepGuardReqStatuses[int(r)%len(stepGuardReqStatuses)]
		step := stepGuardStepStatuses[int(s)%len(stepGuardStepStatuses)]
		user := stepGuardUserStatuses[int(u)%len(stepGuardUserStatuses)]

		allowed := req == "SUBMITTED" &&
			(step == "PENDING" || step == "IN_PROGRESS") &&
			user != "COMPLETED" && user != "REJECTED"

		err := GuardStepWrite(req, step, user)
		if allowed {
			return err == nil
		}
		return err != nil && err.StatusCode() == 409
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Error(err)
	}
}
