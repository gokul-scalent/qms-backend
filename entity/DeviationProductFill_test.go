package entity

import (
	"strings"
	"testing"
	"testing/quick"
)

// Feature: deviation-management-workflow, Property 6: Product part and serial fill
// Validates: Requirements 2.4, 2.5, 2.6, 2.7
//
// The draft rule (a draft never writes the product row) depends on request status, which this pure predicate
// does not take; it is covered where the submit flow calls the predicate.
func TestProperty6_ProductPartAndSerialFill(t *testing.T) {
	cfg := &quick.Config{MaxCount: 100}

	// Written iff stored is empty and supplied is non-empty.
	iff := func(stored, supplied string) bool {
		want := strings.TrimSpace(stored) == "" && strings.TrimSpace(supplied) != ""
		return ShouldFillProductField(stored, supplied) == want
	}
	if err := quick.Check(iff, cfg); err != nil {
		t.Fatalf("fill iff stored empty and supplied non-empty: %v", err)
	}

	// A non-empty stored value is never changed.
	neverOverwrite := func(stored, supplied string) bool {
		if strings.TrimSpace(stored) == "" {
			return true
		}
		return !ShouldFillProductField(stored, supplied)
	}
	if err := quick.Check(neverOverwrite, cfg); err != nil {
		t.Fatalf("non-empty stored value overwritten: %v", err)
	}

	// Empty stored with a non-empty supplied value is always filled; empty supplied never is.
	fillEmpty := func(supplied string) bool {
		s := "x" + supplied
		return ShouldFillProductField("", s) && !ShouldFillProductField("", "") && !ShouldFillProductField("  ", " \t")
	}
	if err := quick.Check(fillEmpty, cfg); err != nil {
		t.Fatalf("empty stored handling: %v", err)
	}
}
