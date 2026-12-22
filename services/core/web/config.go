package web

type Webconfig struct {
	GoogleLoginRedirectLink string `mapstructure:"googleLoginRedirectLink"` // frontend login page, used for error redirects
	DashboardRedirectLink   string `mapstructure:"homeRedirectLink"`        // frontend home page redirect after successful login
	CookieSecure            bool   `mapstructure:"cookieSecure"`
}
