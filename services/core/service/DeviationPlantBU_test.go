package service

import (
	"fmt"
	"math/rand"
	"net/http"
	"reflect"
	"testing"
	"testing/quick"

	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

// plantBUStatuses includes DRAFT and several non-DRAFT statuses.
var plantBUStatuses = []string{
	commonConstants.DEVIATION_REQUEST_STATUS_DRAFT,
	"SUBMITTED", "QA_REVIEW", "APPROVED", "CLOSED", "REJECTED",
}

// plantBUInput is a generated scenario for GuardPlantBU.
// Modes: 0 = omitted, 1 = equal to stored, 2 = different from stored.
type plantBUInput struct {
	Status      string
	StoredPlant string
	StoredBU    string
	PlantMode   int
	BUMode      int
}

// Generate implements quick.Generator.
func (plantBUInput) Generate(r *rand.Rand, _ int) reflect.Value {
	return reflect.ValueOf(plantBUInput{
		Status:      plantBUStatuses[r.Intn(len(plantBUStatuses))],
		StoredPlant: fmt.Sprintf("plant-%d", r.Intn(1000)),
		StoredBU:    fmt.Sprintf("bu-%d", r.Intn(1000)),
		PlantMode:   r.Intn(3),
		BUMode:      r.Intn(3),
	})
}

func plantBUPick(stored string, mode int) *string {
	switch mode {
	case 1:
		s := stored
		return &s
	case 2:
		s := stored + "-changed" // always differs from stored
		return &s
	}
	return nil
}

// Feature: deviation-management-workflow, Property 7: Plant and business unit are immutable after submission
// Validates: Requirements 6.10, 6.12, 6.13, 18.13
func TestProperty7_PlantBUImmutableAfterSubmission(t *testing.T) {
	prop := func(in plantBUInput) bool {
		newPlant := plantBUPick(in.StoredPlant, in.PlantMode)
		newBU := plantBUPick(in.StoredBU, in.BUMode)
		err := GuardPlantBU(in.Status, in.StoredPlant, in.StoredBU, newPlant, newBU)

		wantReject := in.Status != commonConstants.DEVIATION_REQUEST_STATUS_DRAFT &&
			(in.PlantMode == 2 || in.BUMode == 2)
		if wantReject {
			return err != nil && err.StatusCode() == http.StatusBadRequest
		}
		return err == nil
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}
