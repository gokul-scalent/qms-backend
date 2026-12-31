package repo

import (
	"context"
	"database/sql"
	stdErrors "errors"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// MySQL error numbers handled by the workflow repo.
const (
	mysqlLockWaitTimeout uint16 = 1205
	mysqlDeadlock        uint16 = 1213
)

// dwfMaxAttempts is the total number of times a transaction runs when it
// hits a deadlock or lock wait timeout (one retry, a design choice).
const dwfMaxAttempts = 2

// DeviationWorkflowRepoImpl holds the transactional SQL of the deviation
// workflow (steps 2 to 4). Methods are added by later tasks.
//
// Lock order for every path: request row, then workflow step row, then
// step-user rows, then everything else.
type DeviationWorkflowRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationWorkflowRepoImpl(db *sqlx.DB) (*DeviationWorkflowRepoImpl, error) {
	return &DeviationWorkflowRepoImpl{db: db}, nil
}

// dwfResponseError carries an already-decided errors.Response out of a
// transaction body (for example a business 409) without being retried or
// remapped.
type dwfResponseError struct {
	resp errors.Response
}

func (e *dwfResponseError) Error() string { return e.resp.Error() }

// dwfFail makes a transaction body abort with a fixed API response.
func dwfFail(resp errors.Response) error {
	return &dwfResponseError{resp: resp}
}

// dwfIsRetryable reports whether err is a MySQL deadlock or lock wait timeout.
func dwfIsRetryable(err error) bool {
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) {
		return myErr.Number == mysqlDeadlock || myErr.Number == mysqlLockWaitTimeout
	}
	return false
}

// dwfMapError maps an error to a safe API response: a carried response is
// returned as is, ErrNoRows is 404, duplicate key (1062) and exhausted
// deadlock/timeout are 409, anything else is a generic 500. Driver and SQL
// text never reaches the response. The caller logs the real error.
func dwfMapError(err error) errors.Response {
	if err == nil {
		return nil
	}
	var carried *dwfResponseError
	if stdErrors.As(err, &carried) {
		return carried.resp
	}
	if stdErrors.Is(err, sql.ErrNoRows) {
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) {
		switch myErr.Number {
		case mysqlDuplicateEntry, mysqlDeadlock, mysqlLockWaitTimeout:
			return errors.ResponseConflictError(errors.CONFLICT_ERROR)
		}
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}

// withTx runs fn in one transaction (BeginTxx, deferred Rollback, Commit).
// On a deadlock or lock wait timeout the whole transaction is run once more;
// a second failure returns 409. Because fn may run twice it must not keep
// state outside the transaction between attempts.
func (r *DeviationWorkflowRepoImpl) withTx(ctx context.Context, reqID string, op string, fn func(tx *sqlx.Tx) error) errors.Response {
	var err error
	for attempt := 1; attempt <= dwfMaxAttempts; attempt++ {
		err = r.runTx(ctx, fn)
		if err == nil {
			return nil
		}
		if !dwfIsRetryable(err) || attempt == dwfMaxAttempts {
			break
		}
		log.Info("core>repo>deviationWorkflow: "+op+" retrying after lock error", reqID)
	}
	var carried *dwfResponseError
	if !stdErrors.As(err, &carried) {
		log.Error("core>repo>deviationWorkflow: "+op+" failed: "+err.Error(), reqID)
	}
	return dwfMapError(err)
}

func (r *DeviationWorkflowRepoImpl) runTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after Commit
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// dwfStepLock is the minimal state read while locking a workflow step.
type dwfStepLock struct {
	ID     int    `db:"id"`
	Status string `db:"status"`
}

// dwfLockRequest locks the request row (lock order 1). Returns the request
// status. A missing or soft-deleted request yields sql.ErrNoRows (404).
func dwfLockRequest(ctx context.Context, tx *sqlx.Tx, requestID int) (string, error) {
	var status string
	err := tx.GetContext(ctx, &status,
		"SELECT status FROM deviation_requests WHERE id = ? AND deleted_at IS NULL FOR UPDATE", requestID)
	return status, err
}

// dwfLockStep locks one workflow step row of a request (lock order 2).
// Call only after dwfLockRequest. stepName must be a constant, it is used
// as a bound parameter.
func dwfLockStep(ctx context.Context, tx *sqlx.Tx, requestID int, stepName string) (dwfStepLock, error) {
	var step dwfStepLock
	err := tx.GetContext(ctx, &step,
		"SELECT id, status FROM deviation_workflow_steps WHERE deviation_request_id = ? AND step_name = ? FOR UPDATE",
		requestID, stepName)
	return step, err
}

// dwfStepUserLock is one locked step-user row.
type dwfStepUserLock struct {
	ID             int    `db:"id"`
	AssignedUserID int    `db:"assigned_user_id"`
	Status         string `db:"status"`
}

// dwfLockStepUsers locks every step-user row of a step in id order
// (lock order 3). Call only after dwfLockStep.
func dwfLockStepUsers(ctx context.Context, tx *sqlx.Tx, stepID int) ([]dwfStepUserLock, error) {
	var users []dwfStepUserLock
	err := tx.SelectContext(ctx, &users,
		"SELECT id, assigned_user_id, status FROM deviation_workflow_steps_users WHERE deviation_workflow_steps_id = ? ORDER BY id FOR UPDATE",
		stepID)
	return users, err
}

// dwfLockRequestByUUID locks the request row by its public UUID (lock order 1) and returns its
// numeric id and status. A missing or soft-deleted request yields sql.ErrNoRows (404).
func dwfLockRequestByUUID(ctx context.Context, tx *sqlx.Tx, requestUUID string) (int, string, error) {
	var row struct {
		ID     int    `db:"id"`
		Status string `db:"status"`
	}
	err := tx.GetContext(ctx, &row,
		"SELECT id, status FROM deviation_requests WHERE uuid = ? AND deleted_at IS NULL FOR UPDATE", requestUUID)
	return row.ID, row.Status, err
}

const dwfNotCftMemberMsg = "you are not assigned to this deviation request"

// dwfAssessmentState is what the assessment save path has locked and verified. Task 7.4 (final
// submit) continues from it inside the same transaction: the request, step 2 and every step-user
// row are already locked, and the own step-user and own CFT row are checked.
type dwfAssessmentState struct {
	RequestID    int
	Step         dwfStepLock
	StepUsers    []dwfStepUserLock
	OwnStepUser  dwfStepUserLock
	OwnCftMember int // deviation_cft_members.id
}

// dwfPrepareAssessmentTx locks in the fixed order (request, step 2, step-users, own CFT row),
// resolves the acting user's rows (none: 403), applies the write guard (409) and moves the step
// and the own step-user to IN_PROGRESS on first write. It is shared by save and, later, submit.
func dwfPrepareAssessmentTx(ctx context.Context, tx *sqlx.Tx, reqUUID string, actingUserID int) (dwfAssessmentState, error) {
	var st dwfAssessmentState
	requestID, reqStatus, err := dwfLockRequestByUUID(ctx, tx, reqUUID)
	if err != nil {
		return st, err
	}
	st.RequestID = requestID

	st.Step, err = dwfLockStep(ctx, tx, requestID, commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT)
	if err != nil {
		return st, err
	}
	st.StepUsers, err = dwfLockStepUsers(ctx, tx, st.Step.ID)
	if err != nil {
		return st, err
	}

	found := false
	for _, u := range st.StepUsers {
		if u.AssignedUserID == actingUserID {
			st.OwnStepUser = u
			found = true
			break
		}
	}
	if !found {
		return st, dwfFail(errors.ResponseForbiddenRequestError(dwfNotCftMemberMsg))
	}

	err = tx.GetContext(ctx, &st.OwnCftMember,
		"SELECT id FROM deviation_cft_members WHERE deviation_request_id = ? AND user_id = ? AND deleted_at IS NULL ORDER BY id LIMIT 1 FOR UPDATE",
		requestID, actingUserID)
	if stdErrors.Is(err, sql.ErrNoRows) {
		return st, dwfFail(errors.ResponseForbiddenRequestError(dwfNotCftMemberMsg))
	}
	if err != nil {
		return st, err
	}

	if msg := entity.StepWriteConflict(reqStatus, st.Step.Status, st.OwnStepUser.Status); msg != "" {
		return st, dwfFail(errors.ResponseConflictError(msg))
	}

	if st.Step.Status == commonConstants.STEP_STATUS_PENDING {
		if _, err = tx.ExecContext(ctx,
			"UPDATE deviation_workflow_steps SET status = ?, started_at = NOW() WHERE id = ? AND status = ?",
			commonConstants.STEP_STATUS_IN_PROGRESS, st.Step.ID, commonConstants.STEP_STATUS_PENDING); err != nil {
			return st, err
		}
		st.Step.Status = commonConstants.STEP_STATUS_IN_PROGRESS
	}
	if st.OwnStepUser.Status == commonConstants.STEP_USER_STATUS_PENDING {
		if _, err = tx.ExecContext(ctx,
			"UPDATE deviation_workflow_steps_users SET status = ? WHERE id = ? AND status = ?",
			commonConstants.STEP_USER_STATUS_IN_PROGRESS, st.OwnStepUser.ID, commonConstants.STEP_USER_STATUS_PENDING); err != nil {
			return st, err
		}
		st.OwnStepUser.Status = commonConstants.STEP_USER_STATUS_IN_PROGRESS
	}
	return st, nil
}

// dwfWriteOwnCftFieldsTx writes only the fields that were sent (non-nil) on the acting user's own
// CFT row. When nothing was sent the row is left untouched.
func dwfWriteOwnCftFieldsTx(ctx context.Context, tx *sqlx.Tx, cftMemberID int, a entity.CftAssessment) error {
	sets := make([]string, 0, 6)
	args := make([]interface{}, 0, 6)
	add := func(col string, v *string) {
		if v != nil {
			sets = append(sets, col+" = ?")
			args = append(args, *v)
		}
	}
	add("is_request_feasible", a.IsRequestFeasible)
	add("feasibility_remark", a.FeasibilityRemark)
	add("risk_status", a.RiskStatus)
	add("is_validation_required", a.IsValidationRequired)
	add("validation_remark", a.ValidationRemark)
	if len(sets) == 0 {
		return nil
	}
	sets = append(sets, "updated_at = NOW()")
	args = append(args, cftMemberID)
	_, err := tx.ExecContext(ctx, "UPDATE deviation_cft_members SET "+strings.Join(sets, ", ")+" WHERE id = ? AND deleted_at IS NULL", args...)
	return err
}

// SaveAssessment implements service.DeviationWorkflowRepo.SaveAssessment.
//
// submit=false saves the caller's own CFT fields and attachments. submit=true additionally
// validates the stored assessment, completes the caller's step-user record and, when every member
// has completed, closes step 2 and opens step 3 (see dwfSubmitAssessmentTx), all in one transaction.
func (r *DeviationWorkflowRepoImpl) SaveAssessment(ctx context.Context, reqUUID string, actingUserID int, assessment entity.CftAssessment, attachments []entity.DeviationAttachment, submit bool) (entity.StepAssignment, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: SaveAssessment started", reqID)

	var assigned entity.StepAssignment
	resp := r.withTx(ctx, reqID, "SaveAssessment", func(tx *sqlx.Tx) error {
		st, err := dwfPrepareAssessmentTx(ctx, tx, reqUUID, actingUserID)
		if err != nil {
			return err
		}
		if err := dwfWriteOwnCftFieldsTx(ctx, tx, st.OwnCftMember, assessment); err != nil {
			return err
		}
		for _, att := range attachments {
			att.AttachmentType = strings.TrimSpace(att.AttachmentType)
			if att.AttachmentType != commonConstants.ATTACHMENT_TYPE_FEASIBILITY && att.AttachmentType != commonConstants.ATTACHMENT_TYPE_RISK {
				return dwfFail(errors.ResponseBadRequestError("invalid attachment type"))
			}
			att.CreatedBy = actingUserID
			if _, resp := insertDeviationAttachmentTx(ctx, tx, st.RequestID, att); resp != nil {
				return dwfFail(resp)
			}
		}
		if submit {
			var err error
			assigned, err = dwfSubmitAssessmentTx(ctx, tx, st, actingUserID)
			return err
		}
		return nil
	})
	if resp != nil {
		return entity.StepAssignment{}, resp
	}
	log.Info("core>repo>deviationWorkflow: SaveAssessment completed", reqID)
	return assigned, nil
}

const (
	dwfAssessmentIncompleteMsg = "all assessment fields are required for final submission"
	dwfMitigationRequiredMsg   = "at least one mitigation plan is required when risk status is HIGH"
	dwfRiskHigh                = "HIGH"
)

// dwfSubmitAssessmentTx finishes a final submission inside the transaction opened by SaveAssessment,
// after dwfPrepareAssessmentTx and the field and attachment writes. Locks (request, step 2,
// step-users, own CFT row) are already held. Any error aborts and rolls back everything.
func dwfSubmitAssessmentTx(ctx context.Context, tx *sqlx.Tx, st dwfAssessmentState, actingUserID int) (entity.StepAssignment, error) {
	var own struct {
		Feasible   sql.NullString `db:"is_request_feasible"`
		FeasRemark sql.NullString `db:"feasibility_remark"`
		Risk       sql.NullString `db:"risk_status"`
		Validation sql.NullString `db:"is_validation_required"`
		ValRemark  sql.NullString `db:"validation_remark"`
	}
	if err := tx.GetContext(ctx, &own,
		"SELECT is_request_feasible, feasibility_remark, risk_status, is_validation_required, validation_remark FROM deviation_cft_members WHERE id = ? AND deleted_at IS NULL",
		st.OwnCftMember); err != nil {
		return entity.StepAssignment{}, err
	}
	for _, f := range []sql.NullString{own.Feasible, own.FeasRemark, own.Risk, own.Validation, own.ValRemark} {
		if !f.Valid || strings.TrimSpace(f.String) == "" {
			return entity.StepAssignment{}, dwfFail(errors.ResponseBadRequestError(dwfAssessmentIncompleteMsg))
		}
	}

	if own.Risk.String == dwfRiskHigh {
		var n int
		if err := tx.GetContext(ctx, &n,
			"SELECT COUNT(*) FROM deviation_action_plan WHERE deviation_request_id = ? AND plan_type = ? AND created_by = ? AND deleted_at IS NULL",
			st.RequestID, commonConstants.PLAN_TYPE_MITIGATION_PLAN, actingUserID); err != nil {
			return entity.StepAssignment{}, err
		}
		if n == 0 {
			return entity.StepAssignment{}, dwfFail(errors.ResponseBadRequestError(dwfMitigationRequiredMsg))
		}
	}

	if _, err := tx.ExecContext(ctx,
		"UPDATE deviation_workflow_steps_users SET status = ?, completed_at = NOW() WHERE id = ?",
		commonConstants.STEP_USER_STATUS_COMPLETED, st.OwnStepUser.ID); err != nil {
		return entity.StepAssignment{}, err
	}

	// Re-read every step-user status under the step lock (held since dwfPrepareAssessmentTx).
	users, err := dwfLockStepUsers(ctx, tx, st.Step.ID)
	if err != nil {
		return entity.StepAssignment{}, err
	}
	statuses := make([]string, len(users))
	for i, u := range users {
		statuses[i] = u.Status
	}
	if !entity.StepShouldClose(statuses) {
		return entity.StepAssignment{}, nil
	}

	pqHeadID, err := resolveRoleUserTx(ctx, tx, commonConstants.ROLE_CODE_PQ_HEAD)
	if err != nil {
		return entity.StepAssignment{}, err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE deviation_workflow_steps SET status = ?, completed_at = NOW() WHERE id = ?",
		commonConstants.STEP_STATUS_COMPLETED, st.Step.ID); err != nil {
		return entity.StepAssignment{}, err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE deviation_workflow_steps_users SET status = ?, completed_at = COALESCE(completed_at, NOW()) WHERE deviation_workflow_steps_id = ?",
		commonConstants.STEP_USER_STATUS_COMPLETED, st.Step.ID); err != nil {
		return entity.StepAssignment{}, err
	}
	res, err := tx.ExecContext(ctx,
		"INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status) VALUES (?, ?, ?, ?)",
		st.RequestID, commonConstants.STEP_NAME_DEVIATION_APPROVAL, 3, commonConstants.STEP_STATUS_PENDING)
	if err != nil {
		return entity.StepAssignment{}, err
	}
	step3ID, err := res.LastInsertId()
	if err != nil {
		return entity.StepAssignment{}, err
	}
	_, err = tx.ExecContext(ctx,
		"INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES (?, ?, ?, NOW())",
		step3ID, pqHeadID, commonConstants.STEP_USER_STATUS_PENDING)
	if err != nil {
		return entity.StepAssignment{}, err
	}
	return entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: pqHeadID}, nil
}

// dwfRoleUserUnresolvedMsg is the generic 409 message when no user holds the role.
const dwfRoleUserUnresolvedMsg = "no active user is available for the required approval role"

// resolveRoleUserTx returns the id of one active user holding roleCode: the
// lowest users.id among non-deleted, ACTIVE users linked through
// user_roles (deleted_at IS NULL) to a non-deleted, ACTIVE role with that code.
//
// PLACEHOLDER until open question 4 is answered [ASSUMED]. No plant or business
// unit scope is applied, because the scope table is unconfirmed. The existing
// user_plant_roles table is written by repo/User.go but is not present in
// qms_test, so it is not used here. Not production-ready.
//
// q may be a *sqlx.DB or a *sqlx.Tx, so it can run inside a transaction.
// When no user matches, it returns a carried 409 (see dwfFail) with a generic
// message; other errors are returned as is for the caller to log and map.
func resolveRoleUserTx(ctx context.Context, q sqlx.QueryerContext, roleCode string) (int, error) {
	var userID int
	err := sqlx.GetContext(ctx, q, &userID, `
		SELECT u.id
		FROM users u
		INNER JOIN user_roles ur
			ON ur.user_id = u.id
			AND ur.deleted_at IS NULL
		INNER JOIN roles r
			ON r.id = ur.role_id
			AND r.deleted_at IS NULL
			AND r.status = 'ACTIVE'
		WHERE r.code = ?
			AND u.status = 'ACTIVE'
			AND u.deleted_at IS NULL
		ORDER BY u.id
		LIMIT 1`, roleCode)
	if stdErrors.Is(err, sql.ErrNoRows) {
		return 0, dwfFail(errors.ResponseConflictError(dwfRoleUserUnresolvedMsg))
	}
	if err != nil {
		return 0, err
	}
	return userID, nil
}

// ResolveRoleUser implements service.DeviationWorkflowRepo.ResolveRoleUser.
//
// PLACEHOLDER until open question 4 is answered [ASSUMED]: one active holder
// of roleCode, lowest users.id, no plant/BU scope. plantID and buID are
// accepted for the interface and intentionally unused until the scope rule
// is confirmed. Returns 409 with a generic message when nobody holds the role.
func (r *DeviationWorkflowRepoImpl) ResolveRoleUser(ctx context.Context, roleCode string, plantID, buID int) (int, errors.Response) {
	_ = plantID // unused until OQ 4 defines plant scope
	_ = buID    // unused until OQ 4 defines business unit scope
	userID, err := resolveRoleUserTx(ctx, r.db, roleCode)
	if err != nil {
		var carried *dwfResponseError
		if !stdErrors.As(err, &carried) {
			log.Error("core>repo>deviationWorkflow: ResolveRoleUser failed: "+err.Error(), "")
		}
		return 0, dwfMapError(err)
	}
	return userID, nil
}

const (
	dwfPlanStatusPending         = "PENDING"
	dwfPlanNotFoundMsg           = "action plan not found"
	dwfPlanNotOwnerMsg           = "you can only change action plans you created"
	dwfPlanTypeInvalidMsg        = "planType must be MITIGATION_PLAN or PREPARE_CAPA_PLAN"
	dwfPlanNoFieldsMsg           = "no fields to update"
	dwfPlanAttachmentLinkMsg     = "attachment actionPlanId does not match the action plan"
	dwfResponsibleUserInvalidMsg = "responsible user is invalid"
)

// resolveUserByUUID resolves a responsible user's UUID to users.id inside the
// caller's transaction (R8.4, R8.5, R16.1, R16.6). It applies the same
// active-user condition as resolveRoleUserTx.
//
// DEPENDENCY: requires the users.uuid column from migration 000006. Until that
// migration is applied, the query fails with a driver error; it is returned
// unchanged so the transaction wrapper logs it and maps it to a generic 500
// (no SQL text reaches the client).
//
// A missing, inactive or soft-deleted user returns a carried 400.
var resolveUserByUUID = func(ctx context.Context, q sqlx.QueryerContext, userUUID string) (int, error) {
	var userID int
	err := sqlx.GetContext(ctx, q, &userID,
		`SELECT id FROM users WHERE uuid = ? AND status = 'ACTIVE' AND deleted_at IS NULL`, userUUID)
	if stdErrors.Is(err, sql.ErrNoRows) {
		return 0, dwfFail(errors.ResponseBadRequestError(dwfResponsibleUserInvalidMsg))
	}
	if err != nil {
		return 0, err
	}
	return userID, nil
}

// dwfIsCftPlanType reports whether t is a plan type CFT members may manage (R8.1, R8.2).
func dwfIsCftPlanType(t string) bool {
	return t == commonConstants.PLAN_TYPE_MITIGATION_PLAN || t == commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN
}

// dwfOwnPlanTx locks one live CFT-type plan of the request by uuid and checks the acting user
// created it. Missing: sql.ErrNoRows (404). Created by someone else: 403 (R8.8, R9.9).
func dwfOwnPlanTx(ctx context.Context, tx *sqlx.Tx, requestID int, planUUID string, actingUserID int) (int, error) {
	var row struct {
		ID        int           `db:"id"`
		CreatedBy sql.NullInt64 `db:"created_by"`
	}
	err := tx.GetContext(ctx, &row,
		"SELECT id, created_by FROM deviation_action_plan WHERE uuid = ? AND deviation_request_id = ? AND plan_type IN (?, ?) AND deleted_at IS NULL FOR UPDATE",
		planUUID, requestID, commonConstants.PLAN_TYPE_MITIGATION_PLAN, commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN)
	if stdErrors.Is(err, sql.ErrNoRows) {
		return 0, dwfFail(errors.ResponseNotFoundError(dwfPlanNotFoundMsg))
	}
	if err != nil {
		return 0, err
	}
	if !row.CreatedBy.Valid || int(row.CreatedBy.Int64) != actingUserID {
		return 0, dwfFail(errors.ResponseForbiddenRequestError(dwfPlanNotOwnerMsg))
	}
	return row.ID, nil
}

// GetNotifyUser implements service.DeviationWorkflowRepo.GetNotifyUser. It loads only the id,
// name and email of a non-deleted user. Errors are logged here and returned as generic values.
func (r *DeviationWorkflowRepoImpl) GetNotifyUser(ctx context.Context, userID int) (entity.User, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	var row struct {
		ID        int    `db:"id"`
		FirstName string `db:"first_name"`
		LastName  string `db:"last_name"`
		Email     string `db:"email"`
	}
	err := r.db.GetContext(ctx, &row,
		"SELECT id, first_name, last_name, email FROM users WHERE id = ? AND deleted_at IS NULL", userID)
	if err != nil {
		log.Error("core>repo>deviationWorkflow: GetNotifyUser failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.User{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.User{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	return entity.User{ID: row.ID, FirstName: row.FirstName, LastName: row.LastName, Email: row.Email}, nil
}

// AddActionPlan implements service.DeviationWorkflowRepo.AddActionPlan. It returns the new plan
// uuid. The responsible department is not stored (no column; OQ 5, OQ 8, task 7.13).
func (r *DeviationWorkflowRepoImpl) AddActionPlan(ctx context.Context, reqUUID string, actingUserID int, plan entity.ActionPlanInput, attachments []entity.DeviationAttachment) (string, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: AddActionPlan started", reqID)

	if !dwfIsCftPlanType(plan.PlanType) {
		return "", errors.ResponseBadRequestError(dwfPlanTypeInvalidMsg)
	}
	var planUUID string
	resp := r.withTx(ctx, reqID, "AddActionPlan", func(tx *sqlx.Tx) error {
		st, err := dwfPrepareAssessmentTx(ctx, tx, reqUUID, actingUserID)
		if err != nil {
			return err
		}
		responsibleID, err := resolveUserByUUID(ctx, tx, plan.ResponsibleUserUUID)
		if err != nil {
			return err
		}
		planUUID = uuid.NewString() // regenerated on a retried attempt
		res, err := tx.ExecContext(ctx,
			"INSERT INTO deviation_action_plan (uuid, deviation_request_id, plan_type, root_cause, action_plan, target_date, status, responsible_user, created_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			planUUID, st.RequestID, plan.PlanType, plan.RootCause, plan.ActionPlan, plan.TargetDate, dwfPlanStatusPending, responsibleID, actingUserID)
		if err != nil {
			return err
		}
		planID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for _, att := range attachments {
			if att.DeviationActionPlan.UUID != "" && att.DeviationActionPlan.UUID != planUUID {
				return dwfFail(errors.ResponseBadRequestError(dwfPlanAttachmentLinkMsg))
			}
			att.DeviationActionPlan.ID = int(planID)
			att.CreatedBy = actingUserID
			if _, resp := insertDeviationAttachmentTx(ctx, tx, st.RequestID, att); resp != nil {
				return dwfFail(resp)
			}
		}
		return nil
	})
	if resp != nil {
		return "", resp
	}
	log.Info("core>repo>deviationWorkflow: AddActionPlan completed", reqID)
	return planUUID, nil
}

// UpdateActionPlan implements service.DeviationWorkflowRepo.UpdateActionPlan. Only the CFT-authored
// columns are written; ImplementationDate, Status and Remark in the patch are ignored (QA owns them
// in step 4). The responsible department is not stored (OQ 5, OQ 8, task 7.13).
func (r *DeviationWorkflowRepoImpl) UpdateActionPlan(ctx context.Context, reqUUID, planUUID string, actingUserID int, patch entity.ActionPlanPatch) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: UpdateActionPlan started", reqID)

	resp := r.withTx(ctx, reqID, "UpdateActionPlan", func(tx *sqlx.Tx) error {
		st, err := dwfPrepareAssessmentTx(ctx, tx, reqUUID, actingUserID)
		if err != nil {
			return err
		}
		planID, err := dwfOwnPlanTx(ctx, tx, st.RequestID, planUUID, actingUserID)
		if err != nil {
			return err
		}
		sets := make([]string, 0, 5)
		args := make([]interface{}, 0, 6)
		if patch.RootCause != nil {
			sets, args = append(sets, "root_cause = ?"), append(args, *patch.RootCause)
		}
		if patch.ActionPlan != nil {
			sets, args = append(sets, "action_plan = ?"), append(args, *patch.ActionPlan)
		}
		if patch.TargetDate != nil {
			sets, args = append(sets, "target_date = ?"), append(args, *patch.TargetDate)
		}
		if patch.ResponsibleUserUUID != nil {
			responsibleID, err := resolveUserByUUID(ctx, tx, *patch.ResponsibleUserUUID)
			if err != nil {
				return err
			}
			sets, args = append(sets, "responsible_user = ?"), append(args, responsibleID)
		}
		if len(sets) == 0 {
			return dwfFail(errors.ResponseBadRequestError(dwfPlanNoFieldsMsg))
		}
		sets = append(sets, "updated_at = NOW()")
		args = append(args, planID)
		_, err = tx.ExecContext(ctx, "UPDATE deviation_action_plan SET "+strings.Join(sets, ", ")+" WHERE id = ? AND deleted_at IS NULL", args...)
		return err
	})
	if resp == nil {
		log.Info("core>repo>deviationWorkflow: UpdateActionPlan completed", reqID)
	}
	return resp
}

// DeleteActionPlan implements service.DeviationWorkflowRepo.DeleteActionPlan. It soft-deletes by
// storing the plan's own uuid in deleted_at (char(36)).
func (r *DeviationWorkflowRepoImpl) DeleteActionPlan(ctx context.Context, reqUUID, planUUID string, actingUserID int) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: DeleteActionPlan started", reqID)

	resp := r.withTx(ctx, reqID, "DeleteActionPlan", func(tx *sqlx.Tx) error {
		st, err := dwfPrepareAssessmentTx(ctx, tx, reqUUID, actingUserID)
		if err != nil {
			return err
		}
		planID, err := dwfOwnPlanTx(ctx, tx, st.RequestID, planUUID, actingUserID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			"UPDATE deviation_action_plan SET deleted_at = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL", planUUID, planID)
		return err
	})
	if resp == nil {
		log.Info("core>repo>deviationWorkflow: DeleteActionPlan completed", reqID)
	}
	return resp
}

const dwfNotApproverMsg = "you are not assigned to approve this deviation request"

// DecideApproval implements service.DeviationWorkflowRepo.DecideApproval (step 3, PQ Head).
//
// Everything runs in one transaction. Lock order: request, step 3, step-users. The acting user
// must own a step-user row on step 3 (403). The write guard gives 409 when the request is not
// SUBMITTED, the step is closed or the user already decided, so a repeated call changes nothing.
//
// YES: stores the remark in approval_details, inserts the APPROVAL attachments, completes the step
// and the own step-user row, then creates step 4 (sequence 4, PENDING) with one PENDING QA Manager
// step-user. When no QA Manager resolves, resolveRoleUserTx returns 409 and the whole transaction
// rolls back. NO: marks the step and the own step-user REJECTED and the request REJECTED, and
// creates no further step. Attachments passed with NO are stored too (evidence for the decision).
func (r *DeviationWorkflowRepoImpl) DecideApproval(ctx context.Context, reqUUID string, actingUserID int, decision entity.ApprovalDecision, attachments []entity.DeviationAttachment) (entity.StepAssignment, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: DecideApproval started", reqID)

	approved := decision.IsRequestApproved == commonConstants.YES
	if !approved && decision.IsRequestApproved != commonConstants.NO {
		return entity.StepAssignment{}, errors.ResponseBadRequestError("isRequestApproved must be YES or NO")
	}

	var assigned entity.StepAssignment
	resp := r.withTx(ctx, reqID, "DecideApproval", func(tx *sqlx.Tx) error {
		requestID, reqStatus, err := dwfLockRequestByUUID(ctx, tx, reqUUID)
		if err != nil {
			return err
		}
		step, err := dwfLockStep(ctx, tx, requestID, commonConstants.STEP_NAME_DEVIATION_APPROVAL)
		if err != nil {
			return err
		}
		users, err := dwfLockStepUsers(ctx, tx, step.ID)
		if err != nil {
			return err
		}
		var own dwfStepUserLock
		found := false
		for _, u := range users {
			if u.AssignedUserID == actingUserID {
				own = u
				found = true
				break
			}
		}
		if !found {
			return dwfFail(errors.ResponseForbiddenRequestError(dwfNotApproverMsg))
		}
		if msg := entity.StepWriteConflict(reqStatus, step.Status, own.Status); msg != "" {
			return dwfFail(errors.ResponseConflictError(msg))
		}

		for _, att := range attachments {
			att.AttachmentType = strings.TrimSpace(att.AttachmentType)
			if att.AttachmentType != commonConstants.ATTACHMENT_TYPE_APPROVAL {
				return dwfFail(errors.ResponseBadRequestError("invalid attachment type"))
			}
			att.CreatedBy = actingUserID
			if _, resp := insertDeviationAttachmentTx(ctx, tx, requestID, att); resp != nil {
				return dwfFail(resp)
			}
		}

		if !approved {
			return dwfRejectApprovalTx(ctx, tx, requestID, step.ID, own.ID, actingUserID, decision.Remark)
		}

		qaManagerID, err := resolveRoleUserTx(ctx, tx, commonConstants.ROLE_CODE_QA_MANAGER)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE deviation_requests SET is_request_approved = ?, approval_details = ?, updated_by = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL",
			commonConstants.YES, decision.Remark, actingUserID, requestID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE deviation_workflow_steps SET status = ?, completed_at = NOW() WHERE id = ?",
			commonConstants.STEP_STATUS_COMPLETED, step.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE deviation_workflow_steps_users SET status = ?, completed_at = NOW() WHERE id = ?",
			commonConstants.STEP_USER_STATUS_COMPLETED, own.ID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx,
			"INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status) VALUES (?, ?, ?, ?)",
			requestID, commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, 4, commonConstants.STEP_STATUS_PENDING)
		if err != nil {
			return err
		}
		step4ID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			"INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES (?, ?, ?, NOW())",
			step4ID, qaManagerID, commonConstants.STEP_USER_STATUS_PENDING)
		if err != nil {
			return err
		}
		assigned = entity.StepAssignment{StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, UserID: qaManagerID}
		return nil
	})
	if resp != nil {
		return entity.StepAssignment{}, resp
	}
	log.Info("core>repo>deviationWorkflow: DecideApproval completed", reqID)
	return assigned, nil
}

// dwfRejectApprovalTx records a PQ Head rejection: step and own step-user REJECTED, request
// REJECTED with is_request_approved NO and the reason in approval_details. No further step.
func dwfRejectApprovalTx(ctx context.Context, tx *sqlx.Tx, requestID, stepID, stepUserID, actingUserID int, remark string) error {
	if _, err := tx.ExecContext(ctx,
		"UPDATE deviation_requests SET is_request_approved = ?, approval_details = ?, status = ?, updated_by = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL",
		commonConstants.NO, remark, commonConstants.DEVIATION_REQUEST_STATUS_REJECTED, actingUserID, requestID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE deviation_workflow_steps SET status = ?, completed_at = NOW() WHERE id = ?",
		commonConstants.STEP_STATUS_REJECTED, stepID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx,
		"UPDATE deviation_workflow_steps_users SET status = ?, completed_at = NOW() WHERE id = ?",
		commonConstants.STEP_USER_STATUS_REJECTED, stepUserID)
	return err
}

const (
	dwfNotQaManagerMsg        = "you are not assigned to implement CAPA for this deviation request"
	dwfPlanUUIDNotInRequest   = "action plan does not belong to this deviation request"
	dwfPlanStatusInvalidMsg   = "status must be PENDING, IN_PROGRESS or COMPLETED"
	dwfPlanStatusInProgress   = "IN_PROGRESS"
	dwfPlanStatusCompleted    = "COMPLETED"
	dwfCapaAttachmentTypeMsg  = "invalid attachment type"
	dwfCapaPlanUUIDRequiredMs = "planUuid is required"
)

// dwfValidPlanStatus reports whether s is an allowed action plan status (R12.10).
func dwfValidPlanStatus(s string) bool {
	return s == dwfPlanStatusPending || s == dwfPlanStatusInProgress || s == dwfPlanStatusCompleted
}

// SaveCapaImplementation implements service.DeviationWorkflowRepo.SaveCapaImplementation (step 4, R12).
//
// One transaction. Lock order: request, step 4, step-users. The acting user must own a step-user
// row on step 4 (QA assignment, 403). entity.StepWriteConflict gives 409. The first save moves the
// step and the own step-user from PENDING to IN_PROGRESS.
//
// Existing MITIGATION_PLAN / PREPARE_CAPA_PLAN rows get only implementation_date, remark and status
// (R12.6). A plan UUID that is not a live CFT plan of this request returns 400 and rolls back.
// The row is read and locked first so omitted fields keep their stored value and so that a
// no-change update (MySQL reports 0 affected rows without clientFoundRows) is not mistaken for
// a missing row. New IMPLEMENT_CAPA_PLAN rows are created by the acting user. CAPA attachments are
// inserted; attachments named in deleteAttachmentUUIDs are soft-deleted after ownership is checked.
//
// Only new IMPLEMENT_CAPA_PLAN rows can be added: entity.CapaImplementation has no way to address
// an existing IMPLEMENT_CAPA_PLAN row, so updating one needs an entity change (reported to the caller).
func (r *DeviationWorkflowRepoImpl) SaveCapaImplementation(ctx context.Context, reqUUID string, actingUserID int, in entity.CapaImplementation, attachments []entity.DeviationAttachment, deleteAttachmentUUIDs []string) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: SaveCapaImplementation started", reqID)

	for _, u := range in.PlanUpdates {
		if strings.TrimSpace(u.PlanUUID) == "" {
			return errors.ResponseBadRequestError(dwfCapaPlanUUIDRequiredMs)
		}
		if u.Status != nil && !dwfValidPlanStatus(*u.Status) {
			return errors.ResponseBadRequestError(dwfPlanStatusInvalidMsg)
		}
	}
	for _, p := range in.ImplementationPlans {
		if p.Status != "" && !dwfValidPlanStatus(p.Status) {
			return errors.ResponseBadRequestError(dwfPlanStatusInvalidMsg)
		}
	}
	for _, att := range attachments {
		if strings.TrimSpace(att.AttachmentType) != commonConstants.ATTACHMENT_TYPE_CAPA {
			return errors.ResponseBadRequestError(dwfCapaAttachmentTypeMsg)
		}
	}

	resp := r.withTx(ctx, reqID, "SaveCapaImplementation", func(tx *sqlx.Tx) error {
		requestID, reqStatus, err := dwfLockRequestByUUID(ctx, tx, reqUUID)
		if err != nil {
			return err
		}
		step, err := dwfLockStep(ctx, tx, requestID, commonConstants.STEP_NAME_CAPA_IMPLEMENTATION)
		if err != nil {
			return err
		}
		users, err := dwfLockStepUsers(ctx, tx, step.ID)
		if err != nil {
			return err
		}
		var own dwfStepUserLock
		found := false
		for _, u := range users {
			if u.AssignedUserID == actingUserID {
				own, found = u, true
				break
			}
		}
		if !found {
			return dwfFail(errors.ResponseForbiddenRequestError(dwfNotQaManagerMsg))
		}
		if msg := entity.StepWriteConflict(reqStatus, step.Status, own.Status); msg != "" {
			return dwfFail(errors.ResponseConflictError(msg))
		}
		if step.Status == commonConstants.STEP_STATUS_PENDING {
			if _, err := tx.ExecContext(ctx,
				"UPDATE deviation_workflow_steps SET status = ?, started_at = NOW() WHERE id = ? AND status = ?",
				commonConstants.STEP_STATUS_IN_PROGRESS, step.ID, commonConstants.STEP_STATUS_PENDING); err != nil {
				return err
			}
		}
		if own.Status == commonConstants.STEP_USER_STATUS_PENDING {
			if _, err := tx.ExecContext(ctx,
				"UPDATE deviation_workflow_steps_users SET status = ? WHERE id = ? AND status = ?",
				commonConstants.STEP_USER_STATUS_IN_PROGRESS, own.ID, commonConstants.STEP_USER_STATUS_PENDING); err != nil {
				return err
			}
		}

		if len(deleteAttachmentUUIDs) > 0 {
			if resp := softDeleteDeviationAttachmentsTx(ctx, tx, requestID, deleteAttachmentUUIDs); resp != nil {
				return dwfFail(resp)
			}
		}

		for _, u := range in.PlanUpdates {
			if err := dwfUpdatePlanImplementationTx(ctx, tx, requestID, u); err != nil {
				return err
			}
		}

		for _, p := range in.ImplementationPlans {
			if _, err := dwfInsertImplementPlanTx(ctx, tx, requestID, actingUserID, p); err != nil {
				return err
			}
		}

		for _, att := range attachments {
			att.AttachmentType = commonConstants.ATTACHMENT_TYPE_CAPA
			att.CreatedBy = actingUserID
			if planUUID := strings.TrimSpace(att.DeviationActionPlan.UUID); planUUID != "" {
				var planID int
				err := tx.GetContext(ctx, &planID,
					"SELECT id FROM deviation_action_plan WHERE uuid = ? AND deviation_request_id = ? AND deleted_at IS NULL",
					planUUID, requestID)
				if stdErrors.Is(err, sql.ErrNoRows) {
					return dwfFail(errors.ResponseBadRequestError(dwfPlanUUIDNotInRequest))
				}
				if err != nil {
					return err
				}
				att.DeviationActionPlan.ID = planID
			}
			if _, resp := insertDeviationAttachmentTx(ctx, tx, requestID, att); resp != nil {
				return dwfFail(resp)
			}
		}
		return nil
	})
	if resp == nil {
		log.Info("core>repo>deviationWorkflow: SaveCapaImplementation completed", reqID)
	}
	return resp
}

// dwfUpdatePlanImplementationTx writes implementation_date, remark and status of one existing CFT
// plan and nothing else (R12.6). A plan that is not a live MITIGATION_PLAN or PREPARE_CAPA_PLAN of
// the request returns a carried 400 (R12.9), which rolls the transaction back.
func dwfUpdatePlanImplementationTx(ctx context.Context, tx *sqlx.Tx, requestID int, u entity.PlanImplementationUpdate) error {
	var cur struct {
		ImplementationDate sql.NullTime   `db:"implementation_date"`
		Remark             sql.NullString `db:"remark"`
		Status             string         `db:"status"`
	}
	err := tx.GetContext(ctx, &cur,
		"SELECT implementation_date, remark, status FROM deviation_action_plan WHERE uuid = ? AND deviation_request_id = ? AND plan_type IN ('MITIGATION_PLAN','PREPARE_CAPA_PLAN') AND deleted_at IS NULL FOR UPDATE",
		u.PlanUUID, requestID)
	if stdErrors.Is(err, sql.ErrNoRows) {
		return dwfFail(errors.ResponseBadRequestError(dwfPlanUUIDNotInRequest))
	}
	if err != nil {
		return err
	}

	var implDate interface{}
	if u.ImplementationDate != nil {
		implDate = *u.ImplementationDate
	} else if cur.ImplementationDate.Valid {
		implDate = cur.ImplementationDate.Time
	}
	var remark interface{}
	if u.Remark != nil {
		remark = *u.Remark
	} else if cur.Remark.Valid {
		remark = cur.Remark.String
	}
	status := cur.Status
	if u.Status != nil {
		status = *u.Status
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE deviation_action_plan SET implementation_date=?, remark=?, status=? WHERE uuid=? AND deviation_request_id=? AND plan_type IN ('MITIGATION_PLAN','PREPARE_CAPA_PLAN') AND deleted_at IS NULL",
		implDate, remark, status, u.PlanUUID, requestID)
	return err
}

// dwfInsertImplementPlanTx inserts one IMPLEMENT_CAPA_PLAN row created by the acting user.
// The status defaults to PENDING. Returns the new plan uuid.
func dwfInsertImplementPlanTx(ctx context.Context, tx *sqlx.Tx, requestID, actingUserID int, p entity.ActionPlanInput) (string, error) {
	responsibleID, err := resolveUserByUUID(ctx, tx, p.ResponsibleUserUUID)
	if err != nil {
		return "", err
	}
	status := p.Status
	if status == "" {
		status = dwfPlanStatusPending
	}
	var remark interface{}
	if p.Remark != "" {
		remark = p.Remark
	}
	planUUID := uuid.NewString()
	_, err = tx.ExecContext(ctx,
		"INSERT INTO deviation_action_plan (uuid, deviation_request_id, plan_type, root_cause, action_plan, target_date, implementation_date, remark, status, responsible_user, created_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		planUUID, requestID, commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN, p.RootCause, p.ActionPlan, p.TargetDate, p.ImplementationDate, remark, status, responsibleID, actingUserID)
	if err != nil {
		return "", err
	}
	return planUUID, nil
}

const (
	dwfNotQaEffectivenessMsg = "you are not assigned to decide CAPA effectiveness for this deviation request"
	dwfNoCapaPlanMsg         = "at least one CAPA implementation plan is required before deciding effectiveness"
)

// DecideEffectiveness implements service.DeviationWorkflowRepo.DecideEffectiveness (step 4, R13).
//
// One transaction. Lock order: request, step 4, step-users. The acting user must own a step-user
// row on step 4 (QA assignment, 403). entity.StepWriteConflict gives 409, so a repeated call
// changes nothing. At least one live IMPLEMENT_CAPA_PLAN row must exist (R13.5, assumed default;
// 409 otherwise). EFFECTIVENESS attachments are checked before any write (400 on another type).
//
// YES: is_capa_effective=YES, remark in effectiveness_remarks, request ACCEPTED, step and own
// step-user COMPLETED. NO: is_capa_effective=NO, remark stored, request REJECTED, step and own
// step-user REJECTED. Attachments are stored for both decisions.
func (r *DeviationWorkflowRepoImpl) DecideEffectiveness(ctx context.Context, reqUUID string, actingUserID int, decision entity.EffectivenessDecision, attachments []entity.DeviationAttachment) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflow: DecideEffectiveness started", reqID)

	effective := decision.IsCapaEffective == commonConstants.YES
	if !effective && decision.IsCapaEffective != commonConstants.NO {
		return errors.ResponseBadRequestError("isCapaEffective must be YES or NO")
	}
	remark := strings.TrimSpace(decision.Remark)
	if remark == "" {
		return errors.ResponseBadRequestError("remark is required")
	}
	for _, att := range attachments {
		if strings.TrimSpace(att.AttachmentType) != commonConstants.ATTACHMENT_TYPE_EFFECTIVENESS {
			return errors.ResponseBadRequestError("invalid attachment type")
		}
	}

	resp := r.withTx(ctx, reqID, "DecideEffectiveness", func(tx *sqlx.Tx) error {
		requestID, reqStatus, err := dwfLockRequestByUUID(ctx, tx, reqUUID)
		if err != nil {
			return err
		}
		step, err := dwfLockStep(ctx, tx, requestID, commonConstants.STEP_NAME_CAPA_IMPLEMENTATION)
		if err != nil {
			return err
		}
		users, err := dwfLockStepUsers(ctx, tx, step.ID)
		if err != nil {
			return err
		}
		var own dwfStepUserLock
		found := false
		for _, u := range users {
			if u.AssignedUserID == actingUserID {
				own, found = u, true
				break
			}
		}
		if !found {
			return dwfFail(errors.ResponseForbiddenRequestError(dwfNotQaEffectivenessMsg))
		}
		if msg := entity.StepWriteConflict(reqStatus, step.Status, own.Status); msg != "" {
			return dwfFail(errors.ResponseConflictError(msg))
		}

		var planCount int
		if err := tx.GetContext(ctx, &planCount,
			"SELECT COUNT(*) FROM deviation_action_plan WHERE deviation_request_id = ? AND plan_type = ? AND deleted_at IS NULL",
			requestID, commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN); err != nil {
			return err
		}
		if planCount == 0 {
			return dwfFail(errors.ResponseConflictError(dwfNoCapaPlanMsg))
		}

		for _, att := range attachments {
			att.AttachmentType = commonConstants.ATTACHMENT_TYPE_EFFECTIVENESS
			att.CreatedBy = actingUserID
			if _, resp := insertDeviationAttachmentTx(ctx, tx, requestID, att); resp != nil {
				return dwfFail(resp)
			}
		}

		reqNew, flag, stepNew, userNew := commonConstants.DEVIATION_REQUEST_STATUS_REJECTED, commonConstants.NO,
			commonConstants.STEP_STATUS_REJECTED, commonConstants.STEP_USER_STATUS_REJECTED
		if effective {
			reqNew, flag, stepNew, userNew = commonConstants.DEVIATION_REQUEST_STATUS_ACCEPTED, commonConstants.YES,
				commonConstants.STEP_STATUS_COMPLETED, commonConstants.STEP_USER_STATUS_COMPLETED
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE deviation_requests SET is_capa_effective = ?, effectiveness_remarks = ?, status = ?, updated_by = ?, updated_at = NOW() WHERE id = ? AND deleted_at IS NULL",
			flag, remark, reqNew, actingUserID, requestID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE deviation_workflow_steps SET status = ?, completed_at = NOW() WHERE id = ?",
			stepNew, step.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			"UPDATE deviation_workflow_steps_users SET status = ?, completed_at = NOW() WHERE id = ?",
			userNew, own.ID)
		return err
	})
	if resp == nil {
		log.Info("core>repo>deviationWorkflow: DecideEffectiveness completed", reqID)
	}
	return resp
}
