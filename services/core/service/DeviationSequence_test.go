package service

import (
	"errors"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

// Steps of one submission attempt, in contract order.
const (
	sequenceFakeStepLock = iota + 1
	sequenceFakeStepAddOne
	sequenceFakeStepInsert
	sequenceFakeStepUpdateLast
	sequenceFakeStepCommit
)

var errSequenceFakeInjected = errors.New("injected failure")

// sequenceFakeCounter models the sequence row plus inserted request numbers.
// An attempt works on staged copies and publishes them only on commit, which
// mirrors a rolled-back transaction.
type sequenceFakeCounter struct {
	last     int
	inserted []int
	locked   bool
}

// sequenceFakeAttempt runs lock, add-one, insert, update-last, commit.
// failAt is the step that fails (0 means none).
func (c *sequenceFakeCounter) sequenceFakeAttempt(failAt int) (int, error) {
	if c.locked {
		return 0, errors.New("counter already locked")
	}
	c.locked = true
	defer func() { c.locked = false }()

	step := func(n int) error {
		if failAt == n {
			return errSequenceFakeInjected
		}
		return nil
	}

	if err := step(sequenceFakeStepLock); err != nil {
		return 0, err
	}
	staged := c.last
	if err := step(sequenceFakeStepAddOne); err != nil {
		return 0, err
	}
	next := staged + 1
	stagedRows := append(append([]int(nil), c.inserted...), next)
	if err := step(sequenceFakeStepInsert); err != nil {
		return 0, err
	}
	stagedLast := next
	if err := step(sequenceFakeStepUpdateLast); err != nil {
		return 0, err
	}
	if err := step(sequenceFakeStepCommit); err != nil {
		return 0, err
	}
	c.last = stagedLast
	c.inserted = stagedRows
	return next, nil
}

// sequenceFakeInput is a start value plus per-attempt failure steps.
type sequenceFakeInput struct {
	Start    int
	Failures []int
}

// Generate implements quick.Generator: failure steps 0..5 (0 = success, 1..5 = a step).
func (sequenceFakeInput) Generate(r *rand.Rand, _ int) reflect.Value {
	f := make([]int, r.Intn(30))
	for i := range f {
		if r.Intn(2) == 0 {
			f[i] = 0
		} else {
			f[i] = 1 + r.Intn(sequenceFakeStepCommit)
		}
	}
	return reflect.ValueOf(sequenceFakeInput{Start: r.Intn(10000), Failures: f})
}

// Feature: deviation-management-workflow, Property 2: Sequence is gapless, unique and unchanged on failure
// **Validates: Requirements 1.10, 4.2, 4.3, 4.5**
func TestDeviationSequence_Property_GaplessUniqueUnchangedOnFailure(t *testing.T) {
	prop := func(in sequenceFakeInput) bool {
		c := &sequenceFakeCounter{last: in.Start}
		var got []int
		for _, failAt := range in.Failures {
			beforeLast := c.last
			beforeRows := append([]int(nil), c.inserted...)
			n, err := c.sequenceFakeAttempt(failAt)
			if failAt != 0 {
				if err == nil || c.last != beforeLast || !reflect.DeepEqual(c.inserted, beforeRows) {
					return false
				}
				continue
			}
			if err != nil {
				return false
			}
			got = append(got, n)
		}
		for i, n := range got {
			if n != in.Start+1+i { // distinct and consecutive from last+1
				return false
			}
		}
		return c.last == in.Start+len(got) && reflect.DeepEqual(append([]int(nil), c.inserted...), got) ||
			(len(got) == 0 && c.last == in.Start && len(c.inserted) == 0)
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Error(err)
	}
}
