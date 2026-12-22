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
	"golang.org/x/oauth2"
)

type MicrosoftServiceImpl struct {
	MicrosoftOAuth *microsoauth.MicrosoftOAuth
	UserRepo       UserRepo
	Auth           *auth.AuthImpl
}

func NewMicrosoftServiceImpl(
	MicrosoftOAuth *microsoauth.MicrosoftOAuth,
	UserRepo UserRepo,
	Auth *auth.AuthImpl,
) (*MicrosoftServiceImpl, error) {
	MicrosoftOAuth.AuthConfig.Endpoint = microsoauth.MicrosoftEndpoint

	return &MicrosoftServiceImpl{
		MicrosoftOAuth: MicrosoftOAuth,
		UserRepo:       UserRepo,
		Auth:           Auth,
	}, nil
}

func (s *MicrosoftServiceImpl) GenerateLoginLink(ctx context.Context) (string, string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>Microsoft: GenerateLoginLink started", reqID)

	loginURL, cookieValue, err := s.MicrosoftOAuth.GenerateLoginLink(ctx)
	if err != nil {
		log.Error("Microsoft login URL generation failed: "+err.Error(), reqID)
		return "", "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>service>Microsoft: GenerateLoginLink completed", reqID)
	return loginURL, cookieValue, nil
}

func (s *MicrosoftServiceImpl) LoginWithMicrosoft(
	ctx context.Context,
	code string,
	verifier string,
) (*entity.User, string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>microsoft: LoginWithMicrosoft started", reqID)

	if code == "" {
		return nil, "", errors.ResponseBadRequestError("Microsoft authorization code is missing")
	}

	if verifier == "" {
		return nil, "", errors.ResponseBadRequestError("Microsoft PKCE verifier is missing")
	}

	// Exchange authorization code using the original PKCE verifier.
	microsoftToken, err := s.MicrosoftOAuth.AuthConfig.Exchange(
		ctx,
		code,
		oauth2.VerifierOption(verifier),
	)

	if err != nil {
		log.Error("Microsoft token exchange failed: "+err.Error(), reqID)
		return nil, "", errors.ResponseBadRequestError("Microsoft authentication failed")
	}

	if microsoftToken == nil {
		log.Error("Microsoft token exchange returned nil token", reqID)
		return nil, "", errors.ResponseBadRequestError("Microsoft authentication failed")
	}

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

	isExists, errResp := s.UserRepo.IsEmailExists(ctx, email)
	if errResp != nil {
		return nil, "", errResp
	}

	if !isExists {
		return nil, "", errors.ResponseNotFoundError("The corresponding user is not found")
	}

	userEntity, errResp := s.UserRepo.GetUserDetailsForLogin(ctx, email)
	if errResp != nil {
		return nil, "", errResp
	}

	if userEntity == nil || len(userEntity.Role) == 0 {
		return nil, "", errors.ResponseBadRequestError("No active role assigned to this user")
	}

	roleCodes := make([]string, 0, len(userEntity.Role))

	for _, userRole := range userEntity.Role {
		if userRole.Code != "" {
			roleCodes = append(roleCodes, userRole.Code)
		}
	}

	if len(roleCodes) == 0 {
		return nil, "", errors.ResponseBadRequestError("No active role assigned to this user")
	}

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
