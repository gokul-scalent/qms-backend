package service

import (
	"context"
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
	deviationRequestRepo    DeviationRequestRepo
	deviationAttachmentRepo DeviationAttachmentRepo
	fileStorage             FileStorage
	buckets                 BucketResolver
	limits                  DeviationAttachmentLimits
}

func NewDeviationRequestServiceImpl(deviationRequestRepo DeviationRequestRepo, deviationAttachmentRepo DeviationAttachmentRepo, fileStorage FileStorage, buckets BucketResolver, limits DeviationAttachmentLimits, config *Config, communicationService CommunicationService) (*DeviationRequestServiceImpl, error) {
	return &DeviationRequestServiceImpl{
		deviationRequestRepo:    deviationRequestRepo,
		config:                  config,
		communicationService:    communicationService,
		deviationAttachmentRepo: deviationAttachmentRepo,
		fileStorage:             fileStorage,
		buckets:                 buckets,
		limits:                  limits,
	}, nil
}

func (s *DeviationRequestServiceImpl) CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: create deviation request started", reqID)

	deviationRequestID, errResp := s.deviationRequestRepo.CreateDeviationRequest(ctx, deviationRequest)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	if deviationRequestID > 0 {
		if s.config.IsEmailSendingEnabled == commonConstants.YES {
			errResp := s.communicationService.SendNotification(ctx, commonConstants.DEVIATION_REQUEST_REVIEW_NOTIFICATION, entity.User{})
			if errResp != nil {
				log.Error(errResp.Error(), reqID)
			}
		}
	}

	log.Info("core>service>deviationRequest: create deviation request completed & deviation request id is "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequestID, nil
}

// CreateDeviationRequestWithAttachments validates all files, uploads them to the
// Deviation bucket, then writes the request and attachment rows in one repo
// transaction. Uploaded objects are deleted when a later step fails. With no
// files it uses the existing non-transactional create path.
func (s *DeviationRequestServiceImpl) CreateDeviationRequestWithAttachments(ctx context.Context, deviationRequest entity.DeviationRequest, files []entity.AttachmentInput) (int, errors.Response) {
	if len(files) == 0 {
		return s.CreateDeviationRequest(ctx, deviationRequest)
	}
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: create deviation request with attachments started", reqID)

	validated, errResp := ValidateDeviationAttachments(files, s.limits)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	bucket, ok := s.buckets.DeviationBucket()
	if !ok {
		log.Error("core>service>deviationRequest: bucket is not configured for module deviation", reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	var createdBy int
	if session, err := falconContext.GetSessionFromContext(ctx); err == nil {
		createdBy = session.UserID
	}

	uploaded := make([]string, 0, len(validated))
	attachments := make([]entity.DeviationAttachment, 0, len(validated))
	for _, v := range validated {
		key := deviationObjectKey()
		if !isValidDeviationObjectKey(key) {
			log.Error("core>service>deviationRequest: generated object key is invalid", reqID)
			s.cleanupObjects(ctx, bucket, uploaded)
			return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		upload := entity.FileUpload{
			Body:        v.Body,
			Size:        v.Input.Size,
			ContentType: v.DetectedContentType,
			FileName:    v.Input.FileName,
		}
		if errResp := s.fileStorage.UploadFile(ctx, bucket, key, upload); errResp != nil {
			log.Error("core>service>deviationRequest: attachment upload failed: "+errResp.Error(), reqID)
			s.cleanupObjects(ctx, bucket, uploaded)
			return 0, errResp
		}
		uploaded = append(uploaded, key)
		att := entity.DeviationAttachment{
			AttachmentType: v.Input.AttachmentType,
			FilePath:       key,
			CreatedBy:      createdBy,
		}
		att.DeviationActionPlan.ID = v.Input.ActionPlanID
		attachments = append(attachments, att)
	}

	deviationRequestID, errResp := s.deviationRequestRepo.CreateDeviationRequestWithAttachments(ctx, deviationRequest, attachments)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		s.cleanupObjects(ctx, bucket, uploaded)
		return 0, errResp
	}

	log.Info("core>service>deviationRequest: create deviation request with attachments completed & deviation request id is "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequestID, nil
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
	if len(keys) == 0 {
		return
	}
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), deviationCleanupTimout)
	defer cancel()
	for _, key := range keys {
		if errResp := s.fileStorage.DeleteFile(cctx, bucket, key); errResp != nil {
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

func (s *DeviationRequestServiceImpl) DeleteDeviationRequest(ctx context.Context, deviationRequestID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: delete deviation request started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	errResp := s.deviationRequestRepo.DeleteDeviationRequest(ctx, deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>deviationRequest: delete deviation request completed for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	return nil
}

func (s *DeviationRequestServiceImpl) GetDeviationRequestbyID(ctx context.Context, deviationRequestID int) (entity.DeviationRequest, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: get deviation request started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	deviationRequest, errResp := s.deviationRequestRepo.GetDeviationRequestbyID(ctx, deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DeviationRequest{}, errResp
	}

	rows, errResp := s.deviationAttachmentRepo.ListActiveByDeviationRequestID(ctx, deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DeviationRequest{}, errResp
	}

	// Non-nil empty slice so the response serializes "attachments": [].
	deviationRequest.Attachments = make([]entity.DeviationAttachment, 0, len(rows))
	if len(rows) > 0 {
		bucket, ok := s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationRequest: bucket is not configured for module deviation", reqID)
			return entity.DeviationRequest{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		for _, row := range rows {
			att, errResp := s.readAttachment(ctx, bucket, row)
			if errResp != nil {
				log.Error("core>service>deviationRequest: attachment download failed for attachment uuid "+row.UUID+": "+errResp.Error(), reqID)
				return entity.DeviationRequest{}, errResp
			}
			deviationRequest.Attachments = append(deviationRequest.Attachments, att)
		}
	}

	log.Info("core>service>deviationRequest: deviation request fetched successfully for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequest, nil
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

func (s *DeviationRequestServiceImpl) ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationRequest, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: deviation request list started", reqID)

	totalRecords, deviationRequestsEntity, errResp := s.deviationRequestRepo.ListDeviationRequest(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>deviationRequest: deviation request list completed", reqID)
	return totalRecords, deviationRequestsEntity, nil
}
