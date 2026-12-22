package service

import (
	"context"
	"strconv"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type CmsWorkflowMgmtServiceImpl struct {
	cmsWorkflowMgmtRepo CmsWorkflowMgmtRepo
}

func NewCmsWorkflowMgmtServiceImpl(cmsWorkflowMgmtRepo CmsWorkflowMgmtRepo) (*CmsWorkflowMgmtServiceImpl, error) {
	return &CmsWorkflowMgmtServiceImpl{
		cmsWorkflowMgmtRepo: cmsWorkflowMgmtRepo,
	}, nil
}

func (s *CmsWorkflowMgmtServiceImpl) CreateCmsWorkflowMgmt(ctx context.Context, cmsWorkflowMgmt entity.CmsWorkflowMgmt) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cmsWorkflowMgmt: create cms workflow mgmt started", reqID)

	cmsWorkflowMgmtID, errResp := s.cmsWorkflowMgmtRepo.CreateCmsWorkflowMgmt(ctx, cmsWorkflowMgmt)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>cmsWorkflowMgmt: create cms workflow mgmt completed & cms workflow mgmt id is "+strconv.Itoa(cmsWorkflowMgmtID), reqID)
	return cmsWorkflowMgmtID, nil
}

func (s *CmsWorkflowMgmtServiceImpl) PartialUpdateCmsWorkflowMgmt(ctx context.Context, cmsWorkflowMgmt entity.CmsWorkflowMgmt) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cmsWorkflowMgmt: partila update cms workflow mgmt started for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmt.ID), reqID)

	errResp := s.cmsWorkflowMgmtRepo.PartialUpdateCmsWorkflowMgmt(ctx, cmsWorkflowMgmt)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>cmsWorkflowMgmt: update cms workflow mgmt completed for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmt.ID), reqID)
	return nil
}

func (s *CmsWorkflowMgmtServiceImpl) GetCmsWorkflowMgmtbyUUID(ctx context.Context, uuid string) (entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cmsWorkflowMgmt: get cms workflow mgmt started for cms workflow mgmt id "+uuid, reqID)

	cmsWorkflowMgmt, errResp := s.cmsWorkflowMgmtRepo.GetCmsWorkflowMgmtbyUUID(ctx, uuid)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.CmsWorkflowMgmt{}, errResp
	}

	log.Info("core>service>cmsWorkflowMgmt: cms workflow mgmt fetched successfully for cms workflow mgmt id "+uuid, reqID)
	return cmsWorkflowMgmt, nil
}

func (s *CmsWorkflowMgmtServiceImpl) ListCmsWorkflowMgmt(ctx context.Context, filter *filters.ListFilter, module string) (int, []entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cmsWorkflowMgmt: cms workflow mgmt list started", reqID)

	totalRecords, cmsWorkflowMgmtsEntity, errResp := s.cmsWorkflowMgmtRepo.ListCmsWorkflowMgmt(ctx, filter, module)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>cmsWorkflowMgmt: cms workflow mgmt list completed", reqID)
	return totalRecords, cmsWorkflowMgmtsEntity, nil
}
