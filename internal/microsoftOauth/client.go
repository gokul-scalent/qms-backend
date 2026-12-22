package microsoftOauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/log"
	"golang.org/x/oauth2"
)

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

type MicrosoftUser struct {
	ID                string `json:"id"`
	DisplayName       string `json:"displayName"`
	Mail              string `json:"mail"`
	UserPrincipalName string `json:"userPrincipalName"`
	GivenName         string `json:"givenName"`
	Surname           string `json:"surname"`
}

func NewMicrosoftOAuth(config *MicrosoftOAuthConfig) (*MicrosoftOAuth, error) {
	newAuthConfig := oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURL:  config.RedirectURL,
		Endpoint:     MicrosoftEndpoint,
	}

	return &MicrosoftOAuth{
		AuthConfig:         &newAuthConfig,
		ProfileScope:       config.ProfileScope,
		UserReadScope:      config.UserReadScope,
		OpenIdScope:        config.OpenIdScope,
		OfflineAccessScope: config.OfflineAccessScope,
	}, nil
}

// GenerateLoginLink returns:
// 1. Microsoft login URL
// 2. A cookie value containing state and PKCE verifier
// 3. An error, if generation fails
func (m *MicrosoftOAuth) GenerateLoginLink(ctx context.Context) (string, string, error) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>internal>microsoftOAuth: GenerateLoginLink started", reqID)

	// Generate a cryptographically random state.
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		return "", "", fmt.Errorf("failed to generate OAuth state: %w", err)
	}
	state := base64.RawURLEncoding.EncodeToString(stateBytes)

	// Generate PKCE verifier.
	verifier := oauth2.GenerateVerifier()

	loginConfig := *m.AuthConfig
	loginConfig.Scopes = []string{
		m.OpenIdScope,
		m.ProfileScope,
		m.UserReadScope,
		m.OfflineAccessScope,
	}

	// Bind state and verifier to the same browser cookie.
	cookieValue := state + "." + verifier

	loginURL := loginConfig.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "select_account"),
		oauth2.SetAuthURLParam("response_mode", "query"),
		oauth2.S256ChallengeOption(verifier),
	)

	// Preserve your existing scope formatting.
	queryStart := strings.IndexByte(loginURL, '?')
	if queryStart != -1 {
		queryParts := strings.Split(loginURL[queryStart+1:], "&")
		for i, part := range queryParts {
			key, value, hasValue := strings.Cut(part, "=")
			if key == "scope" && hasValue {
				queryParts[i] = key + "=" + strings.ReplaceAll(value, "%20", "+")
				break
			}
		}
		loginURL = loginURL[:queryStart+1] + strings.Join(queryParts, "&")
	}

	log.Info("core>internal>microsoftOAuth: GenerateLoginLink completed", reqID)
	return loginURL, cookieValue, nil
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
