//go:build integration

package repo

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/utils"
)

// Concurrency integration test for the request number sequence (task 14.7; requirements 4.5, 20.8).
//
// N goroutines call SubmitDeviationRequest at the same time. The sequence row is locked inside each
// submit transaction, so the numbers must be distinct, consecutive (no gap), and
// module_request_sequences.dev must advance by exactly the number of successful submits.
//
// Run with the race detector, only against a dedicated test database and after approval:
//
//	go test -race -tags=integration -run TestDeviationSubmit_ConcurrentSequence ./services/core/repo/...
//
// The test skips when the QMS_TEST_* environment is absent (see deviationIntegrationHelpers_test.go).
// It reuses the submitIT fixtures of DeviationRequestSubmit_integration_test.go and assumes no other
// writer touches module_request_sequences.dev while it runs.

const seqITWorkers = 8

// seqITResult is the outcome of one concurrent submit.
type seqITResult struct {
	no      string
	errText string
	ok      bool
}

// seqITSuffix returns the numeric sequence part of a request number (the text after the last "/").
func seqITSuffix(no string) (int, bool) {
	i := strings.LastIndex(no, "/")
	if i < 0 {
		return 0, false
	}
	n, err := strconv.Atoi(no[i+1:])
	return n, err == nil
}

func TestDeviationSubmit_ConcurrentSequence(t *testing.T) {
	f := newSubmitITFixture(t)
	_, productUUID := f.newProduct(t, "P", "S")
	f.newCft(t, f.newUser(t, submitITActive, false), f.newDepartment(t), "", submitITActive, false)
	devBefore := f.dev(t)

	// Build every input before the goroutines start, so t.Fatalf is only called on the test goroutine.
	reqs := make([]entity.DeviationRequest, seqITWorkers)
	atts := make([][]entity.DeviationAttachment, seqITWorkers)
	for i := range reqs {
		reqs[i] = f.request(productUUID, nil, nil)
		atts[i] = f.drawing()
	}

	results := make([]seqITResult, seqITWorkers)
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	ready.Add(seqITWorkers)
	done.Add(seqITWorkers)
	for i := 0; i < seqITWorkers; i++ {
		go func(i int) {
			defer done.Done()
			ready.Done()
			<-start // barrier: every worker is released together
			got, errResp := f.repo.SubmitDeviationRequest(context.Background(), reqs[i], f.initiator, atts[i])
			if errResp != nil {
				results[i] = seqITResult{errText: errResp.Error()}
				return
			}
			results[i] = seqITResult{no: got.DeviationRequestNo, ok: true}
		}(i)
	}
	ready.Wait()
	close(start)
	done.Wait()

	var numbers []string
	var seqs []int
	for i, r := range results {
		if !r.ok {
			t.Logf("worker %d failed: %s", i, r.errText)
			continue
		}
		numbers = append(numbers, r.no)
		n, ok := seqITSuffix(r.no)
		if !ok {
			t.Errorf("worker %d: number %q has no numeric sequence part", i, r.no)
			continue
		}
		seqs = append(seqs, n)
	}
	successes := len(numbers)
	if successes == 0 {
		t.Fatal("no concurrent submit succeeded")
	}

	// Distinct numbers.
	seen := map[string]bool{}
	for _, no := range numbers {
		if seen[no] {
			t.Errorf("number %q was issued twice", no)
		}
		seen[no] = true
	}

	// dev advanced by exactly the number of successes.
	if got, want := f.dev(t), devBefore+successes; got != want {
		t.Errorf("dev = %d, want %d (before %d + %d successes)", got, want, devBefore, successes)
	}

	// Consecutive, no gap: the sequence parts are exactly devBefore+1 .. devBefore+successes.
	sort.Ints(seqs)
	for i, n := range seqs {
		if want := devBefore + 1 + i; n != want {
			t.Errorf("sequence parts = %v, want consecutive from %d", seqs, devBefore+1)
			break
		}
	}

	// The stored numbers match the returned ones and use the expected format.
	fy := utils.FinancialYearIST(time.Now())
	for _, n := range seqs {
		want := entity.FormatDeviationRequestNo(f.buCode, fy, n)
		if !seen[want] {
			t.Errorf("no returned number equals %q", want)
		}
	}
	if got := f.requestCount(t); got != successes {
		t.Errorf("requests of the BU = %d, want %d (one per success, failures rolled back)", got, successes)
	}
}
