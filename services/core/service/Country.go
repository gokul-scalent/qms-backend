package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	tmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type CountryServiceImpl struct {
	countryRepo CountryRepo
}

func NewCountryServiceImpl(countryRepo CountryRepo) (*CountryServiceImpl, error) {
	return &CountryServiceImpl{
		countryRepo: countryRepo,
	}, nil
}

func (s *CountryServiceImpl) ListCountry(ctx context.Context, filter *filters.ListFilter) (int, []entity.Country, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>country: country list started", reqID)

	totalRecords, countrysEntity, errResp := s.countryRepo.ListCountry(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>country: country list completed", reqID)
	return totalRecords, countrysEntity, nil
}
