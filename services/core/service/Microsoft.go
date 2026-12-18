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
		log.Error("didn't get microsoft code", reqID)
		return nil, "", errors.ResponseBadRequestError("Insufficient Permissions")
	}

	token, err := s.MicrosoftOAuth.AuthConfig.Exchange(ctx, code)
	if err != nil || token == nil {
		log.Error("microsoft oauth2 token exchange failed", reqID)
		return nil, "", errors.ResponseBadRequestError("Insufficient Permissions")
	}

	userInfo, err := s.MicrosoftOAuth.GetMicrosoftUserInfo(ctx, token)
	if err != nil {
		log.Error("failed to fetch microsoft user info: "+err.Error(), reqID)
		return nil, "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	email := ""
	if userInfo.Mail != "" {
		email = userInfo.Mail
	} else if userInfo.UserPrincipalName != "" {
		email = userInfo.UserPrincipalName
	}

	if email == "" {
		log.Error("microsoft user email not found", reqID)
		return nil, "", errors.ResponseInternalServerError("Email not found in Microsoft profile")
	}

	isExists, errResp := s.UserRepo.IsEmailExists(ctx, email)
	if errResp != nil {
		log.Error(errResp.Error()+" occurred for email : "+email, reqID)
		return nil, "", errResp
	}

	if !isExists {
		log.Error("microsoft user is not registered in QMS : "+email, reqID)
		return nil, "", errors.ResponseNotFoundError("The correspondant user is not found")
	}

	userEntity, errResp := s.Login(ctx, userInfo, token)
	if errResp != nil {
		log.Error(errResp.Error()+" occurred for email : "+email, reqID)
		return nil, "", errResp
	}

	// Ensure the user has at least one active role.
	if len(userEntity.Role) == 0 {
		log.Error("no active role assigned to user: "+email, reqID)
		return nil, "", errors.ResponseBadRequestError("No active role assigned to this user")
	}

	// Preserve existing session behavior using the first assigned role.
	response, errResp := s.Auth.CreateSession(ctx, auth.CreateSessionRequest{
		UserID: userEntity.ID,
		Role:   userEntity.Role[0].Code,
		TTL:    commonConstants.SESSION_TTL,
	})
	if errResp != nil {
		log.Error(errResp.Error()+" occurred for email : "+email, reqID)
		return nil, "", errResp
	}

	log.Info("core>service>microsoft: LoginWithMicrosoft completed", reqID)
	return userEntity, response.Token, nil
}

func (s *MicrosoftServiceImpl) Login(ctx context.Context, userInfo microsoauth.MicrosoftUser, token *oauth2.Token) (*entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>microsoft: Login started for email : "+userInfo.Mail, reqID)

	// Determine email (use Mail or fallback to UserPrincipalName)
	email := userInfo.Mail
	if email == "" {
		email = userInfo.UserPrincipalName
	}

	// Fetch user details for login
	userEntity, errResp := s.UserRepo.GetUserDetailsForLogin(ctx, email)
	if errResp != nil {
		log.Error(errResp.Error()+" occurred for email : "+email, reqID)
		return nil, errResp
	}

	log.Info("core>service>microsoft: Login completed for email : "+email, reqID)
	return userEntity, nil
}
