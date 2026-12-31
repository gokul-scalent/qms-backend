package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	tmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type CityServiceImpl struct {
	cityRepo CityRepo
}

func NewCityServiceImpl(cityRepo CityRepo) (*CityServiceImpl, error) {
	return &CityServiceImpl{
		cityRepo: cityRepo,
	}, nil
}

func (s *CityServiceImpl) GetCitybyID(ctx context.Context, cityID int) (entity.City, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>city: get city started for city id "+strconv.Itoa(cityID), reqID)

	city, errResp := s.cityRepo.GetCitybyID(ctx, cityID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.City{}, errResp
	}

	log.Info("core>service>city: city fetched successfully for city id "+strconv.Itoa(cityID), reqID)
	return city, nil
}

func (s *CityServiceImpl) ListCity(ctx context.Context, filter *filters.ListFilter) (int, []entity.City, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>city: city list started", reqID)

	totalRecords, citysEntity, errResp := s.cityRepo.ListCity(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>city: city list completed", reqID)
	return totalRecords, citysEntity, nil
}

func (s *CityServiceImpl) CreateCity(ctx context.Context, city *entity.City) (int, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>city: create city started", reqID)

	// Trim space and convert city name to title case before saving to DB
	city.Name = cases.Title(language.English).String(strings.TrimSpace(city.Name))

	cityID, errResp := s.cityRepo.CreateCity(ctx, city)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>city: create city completed", reqID)
	return cityID, nil
}
