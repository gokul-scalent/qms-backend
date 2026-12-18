package web

type Webconfig struct {
	GoogleLoginRedirectLink string `mapstructure:"googleLoginRedirectLink"` // frontend login page, used for error redirects
	DashboardRedirectLink   string `mapstructure:"dashboardRedirectLink"`   // frontend dashboard page opened after successful login
	CookieSecure            bool   `mapstructure:"cookieSecure"`
}
