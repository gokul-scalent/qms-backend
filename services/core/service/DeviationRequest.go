package service

import (
	"bytes"
	"context"
	"net/http"
	"strconv"

	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

const (
	deviationKeyPrefix     = "deviation/"
	deviationCleanupTimout = 10 * time.Second
)

type DeviationRequestServiceImpl struct {
	config                  *Config
	communicationService    CommunicationService
	userRepo                UserRepo
	deviationRequestRepo    DeviationRequestRepo
	deviationAttachmentRepo DeviationAttachmentRepo
	fileStorage             FileStorage
	buckets                 BucketResolver
	limits                  DeviationAttachmentLimits
}

func NewDeviationRequestServiceImpl(deviationRequestRepo DeviationRequestRepo, deviationAttachmentRepo DeviationAttachmentRepo, fileStorage FileStorage, buckets BucketResolver, limits DeviationAttachmentLimits, config *Config, communicationService CommunicationService, userRepo UserRepo) (*DeviationRequestServiceImpl, error) {
	return &DeviationRequestServiceImpl{
		deviationRequestRepo:    deviationRequestRepo,
		config:                  config,
		communicationService:    communicationService,
		userRepo:                userRepo,
		deviationAttachmentRepo: deviationAttachmentRepo,
		fileStorage:             fileStorage,
		buckets:                 buckets,
		limits:                  limits,
	}, nil
}

// CreateDeviationRequest creates a DRAFT or SUBMITTED deviation request for the Session_User. The
// creator always comes from the session, never from the request body. A submission is checked for
// completeness (including the drawing count from the files) before anything is uploaded; files are
// validated, uploaded, and then the repo writes everything in one transaction. Uploaded objects are
// deleted when the repo call fails. The result carries the new uuid, and the request number and CFT
// user IDs only when submitted. After a committed SUBMITTED insert the CFT review emails are sent;
// a draft sends nothing.
func (s *DeviationRequestServiceImpl) CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest, files []entity.AttachmentInput) (entity.DeviationSubmission, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: create deviation request started", reqID)

	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationRequest: create deviation request without a session user", reqID)
		return entity.DeviationSubmission{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	submit := false
	switch deviationRequest.Status {
	case commonConstants.DEVIATION_REQUEST_STATUS_DRAFT:
	case commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED:
		submit = true
	default:
		return entity.DeviationSubmission{}, errors.ResponseBadRequestError("status is invalid")
	}

	if errResp := ValidateAttachmentTypes(files, CreatePatchAttachmentTypes); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DeviationSubmission{}, errResp
	}
	if submit {
		if errResp := submissionCheck(deviationRequest, files); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.DeviationSubmission{}, errResp
		}
	}

	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		validated, errResp := ValidateDeviationAttachments(files, s.limits, nil)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.DeviationSubmission{}, errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationRequest: bucket is not configured for module deviation", reqID)
			return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = s.uploadAttachments(ctx, bucket, validated, userID)
		if errResp != nil {
			return entity.DeviationSubmission{}, errResp
		}
	}

	var result entity.DeviationSubmission
	var errResp errors.Response
	if submit {
		result, errResp = s.deviationRequestRepo.SubmitDeviationRequest(ctx, deviationRequest, userID, attachments)
	} else {
		var id string
		id, errResp = s.deviationRequestRepo.CreateDraftDeviationRequest(ctx, deviationRequest, userID, attachments)
		result = entity.DeviationSubmission{UUID: id}
	}
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		s.cleanupObjects(ctx, bucket, uploaded)
		return entity.DeviationSubmission{}, errResp
	}

	if submit {
		s.afterSubmit(ctx, result)
	}

	log.Info("core>service>deviationRequest: create deviation request completed", reqID)
	return result, nil
}

// submissionCheck runs the completeness rules for a submission before any upload. The stored
// product part/serial and the resolved IDs are only known to the repo, which re-runs the check on
// the final row, so part/serial are not judged here.
func submissionCheck(req entity.DeviationRequest, files []entity.AttachmentInput) errors.Response {
	drawings := 0
	for _, f := range files {
		if f.AttachmentType == commonConstants.ATTACHMENT_TYPE_DRAWING {
			drawings++
		}
	}
	check := req
	if check.BuUUID != "" {
		check.BuID = 1 // placeholder: the real ID is resolved by the repo
	}
	// Stored part/serial are unknown here; the repo re-checks the final row.
	placeholder := "-"
	check.Product.PartNo, check.Product.ProductSerialNo = &placeholder, placeholder
	errs := check.SubmissionErrors(drawings)
	if len(errs) == 0 {
		return nil
	}
	parts := make([]string, 0, len(errs))
	for _, e := range errs {
		parts = append(parts, e.Field+": "+e.Msg)
	}
	return errors.ResponseBadRequestError(strings.Join(parts, "; "))
}

// sessionUserID returns the session user ID, or 0 when the context has no session.
func sessionUserID(ctx context.Context) int {
	if session, err := falconContext.GetSessionFromContext(ctx); err == nil {
		return session.UserID
	}
	return 0
}

// uploadAttachments uploads the validated files to the bucket and returns the
// attachment rows and the uploaded keys. On any failure it deletes the objects
// it already uploaded and returns no keys.
func (s *DeviationRequestServiceImpl) uploadAttachments(ctx context.Context, bucket string, validated []ValidatedAttachment, createdBy int) ([]entity.DeviationAttachment, []string, errors.Response) {
	return uploadDeviationAttachments(ctx, s.fileStorage, bucket, validated, createdBy)
}

// uploadDeviationAttachments is the upload helper shared by the deviation request and workflow services.
func uploadDeviationAttachments(ctx context.Context, storage FileStorage, bucket string, validated []ValidatedAttachment, createdBy int) ([]entity.DeviationAttachment, []string, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	uploaded := make([]string, 0, len(validated))
	attachments := make([]entity.DeviationAttachment, 0, len(validated))
	for _, v := range validated {
		key := deviationObjectKey()
		if !isValidDeviationObjectKey(key) {
			log.Error("core>service>deviationRequest: generated object key is invalid", reqID)
			cleanupDeviationObjects(ctx, storage, bucket, uploaded)
			return nil, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		upload := entity.FileUpload{
			Body:        v.Body,
			Size:        v.Input.Size,
			ContentType: v.DetectedContentType,
			FileName:    v.Input.FileName,
		}
		if errResp := storage.UploadFile(ctx, bucket, key, upload); errResp != nil {
			log.Error("core>service>deviationRequest: attachment upload failed: "+errResp.Error(), reqID)
			cleanupDeviationObjects(ctx, storage, bucket, uploaded)
			return nil, nil, errResp
		}
		uploaded = append(uploaded, key)
		att := entity.DeviationAttachment{
			AttachmentType: v.Input.AttachmentType,
			FilePath:       key,
			CreatedBy:      createdBy,
		}
		att.DeviationActionPlan.UUID = v.Input.ActionPlanUUID
		attachments = append(attachments, att)
	}
	return attachments, uploaded, nil
}

// PartialUpdateDeviationRequestWithAttachments applies the patch, soft-deletes the
// given attachment UUIDs and adds the new files in one repo transaction. Files
// are validated (including the total active count after the change) and uploaded
// first; uploaded objects are deleted when the repo call fails. With no files and
// no UUIDs nothing is uploaded and the repo call still runs under its row lock.
func (s *DeviationRequestServiceImpl) PartialUpdateDeviationRequestWithAttachments(ctx context.Context, requestUUID string, patch entity.DeviationRequestPatch, files []entity.AttachmentInput, deleteAttachmentUUIDs []string, submit bool) (entity.DeviationSubmission, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: partial update with attachments started", reqID)

	updatedBy := sessionUserID(ctx)
	if updatedBy <= 0 {
		log.Error("core>service>deviationRequest: partial update without a session user", reqID)
		return entity.DeviationSubmission{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		if errResp := ValidateAttachmentTypes(files, CreatePatchAttachmentTypes); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.DeviationSubmission{}, errResp
		}
		// The request id is needed to read the active attachments; no row is a 404 before any upload.
		current, errResp := s.deviationRequestRepo.GetDeviationRequestByUUID(ctx, requestUUID)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.DeviationSubmission{}, errResp
		}
		active, errResp := s.deviationAttachmentRepo.ListActiveByDeviationRequestID(ctx, current.ID)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.DeviationSubmission{}, errResp
		}
		// Only active rows named in the delete list free a slot; unknown UUIDs free nothing
		// (the repo rejects them with 400).
		deleting := make(map[string]struct{}, len(deleteAttachmentUUIDs))
		for _, u := range deleteAttachmentUUIDs {
			deleting[u] = struct{}{}
		}
		remaining := 0
		existing := make(map[string]int)
		for _, row := range active {
			if _, gone := deleting[row.UUID]; gone {
				continue
			}
			remaining++
			existing[row.AttachmentType]++
		}
		if remaining+len(files) > s.limits.MaxAttachments {
			log.Error("core>service>deviationRequest: attachment count would exceed the limit", reqID)
			return entity.DeviationSubmission{}, errors.ResponseBadRequestError(deviationAttachmentTooManyMsg)
		}
		validated, errResp := ValidateDeviationAttachments(files, s.limits, existing)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.DeviationSubmission{}, errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationRequest: bucket is not configured for module deviation", reqID)
			return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = s.uploadAttachments(ctx, bucket, validated, updatedBy)
		if errResp != nil {
			return entity.DeviationSubmission{}, errResp
		}
	}

	submission, errResp := s.deviationRequestRepo.PartialUpdateDeviationRequestWithAttachments(ctx, requestUUID, updatedBy, patch, attachments, deleteAttachmentUUIDs, submit)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		s.cleanupObjects(ctx, bucket, uploaded)
		return entity.DeviationSubmission{}, errResp
	}

	if submit {
		s.afterSubmit(ctx, submission)
	}

	log.Info("core>service>deviationRequest: partial update with attachments completed", reqID)
	return submission, nil
}

// afterSubmit runs once a submit transition has committed and sends the DEVIATION_REQUEST_REVIEW email to
// each CFT user of the submission, using that member's own user record. Nothing is sent when email sending
// is not enabled or when there are no CFT users. Every failure is logged and ignored: the request is already
// committed and the caller's result never changes. Error text is not returned to the client.
func (s *DeviationRequestServiceImpl) afterSubmit(ctx context.Context, submission entity.DeviationSubmission) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	if s.config == nil || s.config.IsEmailSendingEnabled != commonConstants.YES || len(submission.CftUserIDs) == 0 {
		return
	}
	if s.communicationService == nil || s.userRepo == nil {
		log.Error("core>service>deviationRequest: CFT review email skipped, notification dependencies are not configured", reqID)
		return
	}

	// Detach from request cancellation: the commit already happened and the emails should still go out.
	nctx := context.WithoutCancel(ctx)
	sent := make(map[int]struct{}, len(submission.CftUserIDs))
	for _, userID := range submission.CftUserIDs {
		if _, dup := sent[userID]; dup {
			continue
		}
		sent[userID] = struct{}{}

		user, errResp := s.userRepo.GetUserbyID(nctx, userID)
		if errResp != nil {
			log.Error("core>service>deviationRequest: CFT review email skipped, user lookup failed for user id "+strconv.Itoa(userID)+": "+errResp.Error(), reqID)
			continue
		}
		// The review email is addressed to the member and must carry no credentials or session data.
		user.Password = ""
		user.SessionToken = ""
		if errResp := s.communicationService.SendNotification(nctx, commonConstants.DEVIATION_REQUEST_REVIEW_NOTIFICATION, user); errResp != nil {
			log.Error("core>service>deviationRequest: CFT review email failed for user id "+strconv.Itoa(userID)+": "+errResp.Error(), reqID)
		}
	}
}

// deviationObjectKey returns "deviation/<uuid v4>" with no extension or client-supplied part.
func deviationObjectKey() string {
	return deviationKeyPrefix + uuid.NewString()
}

// isValidDeviationObjectKey applies the object key rules (safe characters, no
// traversal, at most 512 bytes) to the exact shape "deviation/<uuid v4>".
func isValidDeviationObjectKey(key string) bool {
	if len(key) > 512 || !strings.HasPrefix(key, deviationKeyPrefix) {
		return false
	}
	id, err := uuid.Parse(key[len(deviationKeyPrefix):])
	return err == nil && id.Version() == 4 && key == deviationKeyPrefix+id.String()
}

// cleanupObjects deletes exactly the given keys, detached from request
// cancellation. Failures are logged and never change the response.
func (s *DeviationRequestServiceImpl) cleanupObjects(ctx context.Context, bucket string, keys []string) {
	cleanupDeviationObjects(ctx, s.fileStorage, bucket, keys)
}

// cleanupDeviationObjects is the cleanup helper shared by the deviation request and workflow services.
func cleanupDeviationObjects(ctx context.Context, storage FileStorage, bucket string, keys []string) {
	if len(keys) == 0 {
		return
	}
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), deviationCleanupTimout)
	defer cancel()
	for _, key := range keys {
		if errResp := storage.DeleteFile(cctx, bucket, key); errResp != nil {
			log.Error("core>service>deviationRequest: cleanup of uploaded attachment failed for key "+key+": "+errResp.Error(), reqID)
		}
	}
}

func (s *DeviationRequestServiceImpl) PartialUpdateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: partila update deviation request started for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)

	errResp := s.deviationRequestRepo.PartialUpdateDeviationRequest(ctx, deviationRequest)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>deviationRequest: update deviation request completed for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)
	return nil
}

// DeleteDeviationRequest soft-deletes a request by uuid. ASSUMED (OQ 12): only the creator may delete
// (403) and only while the request is DRAFT (409). No session is 401; a missing or deleted request is 404.
func (s *DeviationRequestServiceImpl) DeleteDeviationRequest(ctx context.Context, requestUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: delete deviation request started", reqID)

	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationRequest: delete deviation request without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	current, errResp := s.deviationRequestRepo.GetDeviationRequestByUUID(ctx, requestUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	if current.CreatedBy != userID {
		log.Error("core>service>deviationRequest: delete denied, session user is not the creator", reqID)
		return errors.ResponseForbiddenRequestError(errors.FORBIDDEN_ERROR)
	}
	if current.Status != commonConstants.DEVIATION_REQUEST_STATUS_DRAFT {
		log.Error("core>service>deviationRequest: delete denied, request is not a draft", reqID)
		return errors.ResponseConflictError("only a draft deviation request can be deleted")
	}

	if errResp := s.deviationRequestRepo.SoftDeleteDeviationRequestByUUID(ctx, requestUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>deviationRequest: delete deviation request completed", reqID)
	return nil
}

// GetDeviationRequestbyUUID returns the step-wise detail of one request. The session user is required (401);
// a request that is missing or not visible to that user is a 404 from the repo.
func (s *DeviationRequestServiceImpl) GetDeviationRequestbyUUID(ctx context.Context, requestUUID string) (entity.DeviationDetail, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: get deviation request started", reqID)

	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationRequest: get deviation request without a session user", reqID)
		return entity.DeviationDetail{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	detail, errResp := s.deviationRequestRepo.GetDeviationDetail(ctx, userID, requestUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DeviationDetail{}, errResp
	}

	log.Info("core>service>deviationRequest: deviation request fetched successfully", reqID)
	return detail, nil
}

// DownloadDeviationAttachment returns the content of one active attachment of a request the session
// user can see. No session is 401; a missing, soft-deleted, other-request or not-visible attachment is
// a 404 from the repo. The object is read through FileStorage (size-bounded by readAttachment) and the
// content type is detected from the bytes. Bucket and key never reach the caller or an error.
func (s *DeviationRequestServiceImpl) DownloadDeviationAttachment(ctx context.Context, requestUUID, attachmentUUID string) (entity.FileDownload, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: download attachment started", reqID)

	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationRequest: download attachment without a session user", reqID)
		return entity.FileDownload{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	row, errResp := s.deviationRequestRepo.GetActiveAttachmentForDownload(ctx, userID, requestUUID, attachmentUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.FileDownload{}, errResp
	}

	bucket, ok := s.buckets.DeviationBucket()
	if !ok {
		log.Error("core>service>deviationRequest: bucket is not configured for module deviation", reqID)
		return entity.FileDownload{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	loaded, errResp := s.readAttachment(ctx, bucket, row)
	if errResp != nil {
		log.Error("core>service>deviationRequest: download attachment read failed: "+errResp.Error(), reqID)
		if errResp.StatusCode() == http.StatusNotFound {
			return entity.FileDownload{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.FileDownload{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	fileName := loaded.FileName
	if fileName == "" {
		fileName = row.UUID
	}

	log.Info("core>service>deviationRequest: download attachment completed", reqID)
	return entity.FileDownload{
		Body:          io.NopCloser(bytes.NewReader(loaded.Data)),
		ContentType:   http.DetectContentType(loaded.Data),
		ContentLength: int64(len(loaded.Data)),
		FileName:      fileName,
	}, nil
}

// readAttachment downloads the object of one attachment row. The body is read up
// to MaxFileSizeBytes+1 and closed before returning. Errors carry no key or bucket.
func (s *DeviationRequestServiceImpl) readAttachment(ctx context.Context, bucket string, row entity.DeviationAttachment) (entity.DeviationAttachment, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)

	download, errResp := s.fileStorage.DownloadFile(ctx, bucket, row.FilePath)
	if errResp != nil {
		return entity.DeviationAttachment{}, errResp
	}
	if download.Body == nil {
		return entity.DeviationAttachment{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer download.Body.Close()

	data, err := io.ReadAll(io.LimitReader(download.Body, s.limits.MaxFileSizeBytes+1))
	if err != nil {
		log.Error("core>service>deviationRequest: reading attachment content failed: "+err.Error(), reqID)
		return entity.DeviationAttachment{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if int64(len(data)) > s.limits.MaxFileSizeBytes {
		log.Error("core>service>deviationRequest: attachment exceeds the maximum allowed size", reqID)
		return entity.DeviationAttachment{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	row.FileName = download.FileName
	row.ContentType = download.ContentType
	row.Data = data
	return row, nil
}

// ListDeviationRequest returns the page of requests visible to the session user (401 without one).
func (s *DeviationRequestServiceImpl) ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: deviation request list started", reqID)

	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationRequest: list without a session user", reqID)
		return 0, nil, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	totalRecords, items, errResp := s.deviationRequestRepo.ListDeviationRequest(ctx, userID, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>deviationRequest: deviation request list completed", reqID)
	return totalRecords, items, nil
}
