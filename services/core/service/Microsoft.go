package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/internal/auth"
	microsoauth "github.com/scalent.io/qms-backend/internal/microsoftOauth"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type MicrosoftServiceImpl struct {
	MicrosoftOAuth *microsoauth.MicrosoftOAuth
	UserRepo       UserRepo
	Auth           *auth.AuthImpl
}

func NewMicrosoftServiceImpl(MicrosoftOAuth *microsoauth.MicrosoftOAuth, UserRepo UserRepo, Auth *auth.AuthImpl) (*MicrosoftServiceImpl, error) {
	MicrosoftOAuth.AuthConfig.Endpoint = microsoauth.MicrosoftEndpoint
	return &MicrosoftServiceImpl{
		MicrosoftOAuth: MicrosoftOAuth,
		UserRepo:       UserRepo,
		Auth:           Auth,
	}, nil
}

func (s *MicrosoftServiceImpl) GenerateLoginLink(ctx context.Context) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>Microsoft: GenerateLoginLink started", reqID)

	url := s.MicrosoftOAuth.GenerateLoginLink(ctx)

	log.Info("core>service>Microsoft: GenerateLoginLink completed", reqID)
	return url, nil
}

func (s *MicrosoftServiceImpl) LoginWithMicrosoft(ctx context.Context, code string, oauthState string) (*entity.User, string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>microsoft: LoginWithMicrosoft started", reqID)

	if code == "" {
		return nil, "", errors.ResponseBadRequestError("Microsoft authorization code is missing")
	}

	// Exchange authorization code for Microsoft access token.
	microsoftToken, err := s.MicrosoftOAuth.AuthConfig.Exchange(ctx, code)
	if err != nil || microsoftToken == nil {
		log.Error("Microsoft token exchange failed", reqID)
		return nil, "", errors.ResponseBadRequestError("Microsoft authentication failed")
	}

	// Get Microsoft user profile.
	userInfo, err := s.MicrosoftOAuth.GetMicrosoftUserInfo(ctx, microsoftToken)
	if err != nil {
		log.Error("Microsoft user info failed: "+err.Error(), reqID)
		return nil, "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	email := userInfo.Mail
	if email == "" {
		email = userInfo.UserPrincipalName
	}

	if email == "" {
		return nil, "", errors.ResponseBadRequestError("Email not found in Microsoft profile")
	}

	// Check whether the user exists in QMS.
	isExists, errResp := s.UserRepo.IsEmailExists(ctx, email)
	if errResp != nil {
		return nil, "", errResp
	}

	if !isExists {
		return nil, "", errors.ResponseNotFoundError("The corresponding user is not found")
	}

	// Fetch QMS user with all active roles.
	userEntity, errResp := s.UserRepo.GetUserDetailsForLogin(ctx, email)
	if errResp != nil {
		return nil, "", errResp
	}

	if userEntity == nil || len(userEntity.Role) == 0 {
		return nil, "", errors.ResponseBadRequestError("No active role assigned to this user")
	}

	// Collect all active role codes.
	roleCodes := make([]string, 0, len(userEntity.Role))

	for _, userRole := range userEntity.Role {
		if userRole.Code != "" {
			roleCodes = append(roleCodes, userRole.Code)
		}
	}

	if len(roleCodes) == 0 {
		return nil, "", errors.ResponseBadRequestError("No active role assigned to this user")
	}

	// First role remains the primary role for Casbin.
	sessionResponse, errResp := s.Auth.CreateSession(ctx, auth.CreateSessionRequest{
		UserID:    userEntity.ID,
		Role:      roleCodes[0],
		Roles:     roleCodes,
		FirstName: userEntity.FirstName,
		LastName:  userEntity.LastName,
		TTL:       commonConstants.SESSION_TTL,
	})
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return nil, "", errResp
	}

	log.Info("core>service>microsoft: LoginWithMicrosoft completed", reqID)
	return userEntity, sessionResponse.Token, nil
}
