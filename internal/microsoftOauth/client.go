package microsoftOauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/log"
	"golang.org/x/oauth2"
)

// MicrosoftOAuthConfig holds config values from config.yaml
type MicrosoftOAuthConfig struct {
	ClientID           string `mapstructure:"clientID"`
	ClientSecret       string `mapstructure:"clientSecret"`
	TenantID           string `mapstructure:"tenantID"`
	RedirectURL        string `mapstructure:"redirectUrl"`
	ProfileScope       string `mapstructure:"profileScope"`
	UserReadScope      string `mapstructure:"userReadScope"`
	OpenIdScope        string `mapstructure:"openIdScope"`
	OfflineAccessScope string `mapstructure:"offlineAccessScope"`
	Endpoint           oauth2.Endpoint
}

type MicrosoftOAuth struct {
	AuthConfig         *oauth2.Config
	ProfileScope       string
	UserReadScope      string
	OpenIdScope        string
	OfflineAccessScope string
}

var MicrosoftEndpoint = oauth2.Endpoint{
	AuthURL:  "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
	TokenURL: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
}

func microsoftAuthCodeURL(config *oauth2.Config, state string, opts ...oauth2.AuthCodeOption) string {
	authURL := config.AuthCodeURL(state, opts...)
	queryStart := strings.IndexByte(authURL, '?')
	if queryStart == -1 {
		return authURL
	}

	queryParts := strings.Split(authURL[queryStart+1:], "&")
	for i, part := range queryParts {
		key, value, hasValue := strings.Cut(part, "=")
		if key == "scope" && hasValue {
			queryParts[i] = key + "=" + strings.ReplaceAll(value, "%20", "+")
			break
		}
	}

	return authURL[:queryStart+1] + strings.Join(queryParts, "&")
}

type MicrosoftUser struct {
	ID                string `json:"id"`
	DisplayName       string `json:"displayName"`
	Mail              string `json:"mail"`
	UserPrincipalName string `json:"userPrincipalName"`
	GivenName         string `json:"givenName"`
	Surname           string `json:"surname"`
}

func NewMicrosoftOAuth(AuthConfig *MicrosoftOAuthConfig) (*MicrosoftOAuth, error) {
	newAuthConfig := oauth2.Config{
		ClientID:     AuthConfig.ClientID,
		ClientSecret: AuthConfig.ClientSecret,
		RedirectURL:  AuthConfig.RedirectURL,
		Endpoint:     MicrosoftEndpoint,
	}

	return &MicrosoftOAuth{
		AuthConfig:         &newAuthConfig,
		ProfileScope:       AuthConfig.ProfileScope,
		UserReadScope:      AuthConfig.UserReadScope,
		OpenIdScope:        AuthConfig.OpenIdScope,
		OfflineAccessScope: AuthConfig.OfflineAccessScope,
	}, nil
}

func (m *MicrosoftOAuth) GenerateLoginLink(ctx context.Context) string {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>internal>microsoftOAuth: GenerateLoginLink started", reqID)

	loginScopes := []string{
		m.OpenIdScope,
		m.ProfileScope,
		m.UserReadScope,
		m.OfflineAccessScope,
	}
	loginConfig := *m.AuthConfig
	loginConfig.Scopes = loginScopes

	b := []byte("auth_type=login")
	oauthState := base64.URLEncoding.EncodeToString(b)

	url := microsoftAuthCodeURL(&loginConfig,
		oauthState,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "select_account"),
		oauth2.SetAuthURLParam("response_mode", "query"),
	)

	log.Info("core>internal>microsoftOAuth: GenerateLoginLink completed", reqID)
	return url
}

func (m *MicrosoftOAuth) GetMicrosoftUserInfo(ctx context.Context, accessToken *oauth2.Token) (MicrosoftUser, error) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>internal>microsoftOAuth: GetMicrosoftUserInfo started", reqID)

	client := m.AuthConfig.Client(ctx, accessToken)

	result := MicrosoftUser{}

	resp, err := client.Get("https://graph.microsoft.com/v1.0/me")
	if err != nil {
		return result, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return result, fmt.Errorf("Microsoft Graph user info returned status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("failed to decode response: %w", err)
	}

	log.Info("core>internal>microsoftOAuth: GetMicrosoftUserInfo completed", reqID)
	return result, nil
}
