//go:build integration

package repo

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// Shared harness for the deviation workflow integration tests (tasks 14.2 to 14.7).
//
// It reuses the environment variables of openDeviationTestEnv in
// DeviationAttachment_integration_test.go:
//
//	QMS_TEST_DB_HOST, QMS_TEST_DB_USER, QMS_TEST_DB_PASS, QMS_TEST_DB_NAME (must contain "test")
//	(optional) QMS_TEST_DB_PORT, default 3306
//	QMS_TEST_DEVIATION_PLANT_ID, QMS_TEST_DEVIATION_BU_ID, QMS_TEST_DEVIATION_PRODUCT_ID
//	QMS_TEST_ATTACHMENT_TYPE
//
// Rules enforced here:
//   - the run is refused when the database name is a known dev name (hardcoded list, plus every
//     `name:` value in services/core/app/config.yaml.template) or does not contain "test";
//   - each test creates its own data under a unique UUID-based token and removes it with t.Cleanup;
//   - nothing is applied to the schema (no migration is run).

// deviationDevDBNames are database names that must never be used by integration tests.
var deviationDevDBNames = []string{"qmsdb", "falcondb", "qms_db"}

var configNameLine = regexp.MustCompile(`^\s*name:\s*["']?([^"'\s#]+)`)

// deviationTemplateDBNames reads the `name:` values of the config template, best effort.
// A missing file is not an error: the hardcoded list still applies.
func deviationTemplateDBNames() []string {
	raw, err := os.ReadFile("../app/config.yaml.template")
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(string(raw), "\n") {
		if m := configNameLine.FindStringSubmatch(line); m != nil {
			names = append(names, m[1])
		}
	}
	return names
}

// checkDeviationTestDBName returns an error when name is unsafe for integration tests.
func checkDeviationTestDBName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("database name is empty")
	}
	for _, dev := range append(append([]string{}, deviationDevDBNames...), deviationTemplateDBNames()...) {
		if strings.EqualFold(name, dev) {
			return fmt.Errorf("database name %q is a dev database name", name)
		}
	}
	if !strings.Contains(strings.ToLower(name), "test") {
		return fmt.Errorf("database name %q does not contain \"test\"", name)
	}
	return nil
}

// deviationTestTables are the only tables the harness may delete from (compile-time constants,
// so they can be interpolated into SQL). Children come before parents in deletion order.
var deviationTestTables = map[string]bool{
	"deviation_attachments":            true,
	"deviation_action_plan":            true,
	"deviation_cft_members":            true,
	"deviation_workflow_steps_users":   true,
	"deviation_workflow_steps":         true,
	"deviation_requests_log":           true,
	"deviation_requests":               true,
	"products":                         true,
	"deviation_request_number_counter": true,
}

// deviationHarness is the per-test environment: the test DB plus a unique token.
type deviationHarness struct {
	deviationTestEnv
	// Token is unique to this test. Use it in every string that identifies test data.
	Token string
}

// openDeviationHarness connects to the test database. It refuses to run against a dev or
// non-test database, and skips (reporting "NOT RUN") when the environment is not configured.
func openDeviationHarness(t *testing.T) deviationHarness {
	t.Helper()
	// Check the name first so a dev name fails even before the other variables are validated.
	if name := os.Getenv("QMS_TEST_DB_NAME"); name != "" {
		if err := checkDeviationTestDBName(name); err != nil {
			t.Fatalf("refusing to run: QMS_TEST_DB_NAME: %v", err)
		}
	}
	env := openDeviationTestEnv(t)
	return deviationHarness{deviationTestEnv: env, Token: newDeviationToken()}
}

// newDeviationToken returns a unique, UUID-based token for naming test data.
func newDeviationToken() string {
	return "it-" + uuid.NewString()
}

// Unique returns a unique string derived from the test token, for example for a UUID column
// or a request number. Each call returns a different value.
func (h deviationHarness) Unique(prefix string) string {
	return prefix + "-" + uuid.NewString()
}

// CleanupWhere registers a t.Cleanup that deletes rows from table where column equals value.
// Cleanups run last-in-first-out, so register parents before children. Only whitelisted
// tables are accepted, and the column must be a plain identifier. Errors are logged, not fatal.
func (h deviationHarness) CleanupWhere(t *testing.T, table, column string, value any) {
	t.Helper()
	if !deviationTestTables[table] {
		t.Fatalf("harness: table %q is not allowed for cleanup", table)
	}
	if !regexp.MustCompile(`^[a-z_]+$`).MatchString(column) {
		t.Fatalf("harness: invalid column %q", column)
	}
	query := "DELETE FROM " + table + " WHERE " + column + " = ?"
	t.Cleanup(func() {
		if _, err := h.db.Exec(query, value); err != nil {
			t.Logf("cleanup %s.%s: %v", table, column, err)
		}
	})
}

// CleanupRequestChildren registers cleanup of the child rows of one deviation request, by its
// numeric ID. Register it after the request's own cleanup (registerCleanup) so that it runs first.
func (h deviationHarness) CleanupRequestChildren(t *testing.T, requestID int) {
	t.Helper()
	t.Cleanup(func() {
		stmts := []string{
			"DELETE FROM deviation_workflow_steps_users WHERE deviation_workflow_steps_id IN (SELECT id FROM deviation_workflow_steps WHERE deviation_request_id = ?)",
			"DELETE FROM deviation_workflow_steps WHERE deviation_request_id = ?",
			"DELETE FROM deviation_cft_members WHERE deviation_request_id = ?",
			"DELETE FROM deviation_action_plan WHERE deviation_request_id = ?",
			"DELETE FROM deviation_requests_log WHERE deviation_request_id = ?",
		}
		for _, s := range stmts {
			if _, err := h.db.Exec(s, requestID); err != nil {
				t.Logf("cleanup children of request %d: %v", requestID, err)
			}
		}
	})
}

// DB exposes the connection for assertions and setup in tests.
func (h deviationHarness) DB() *sqlx.DB { return h.db }
