package web

type Webconfig struct {
	GoogleLoginRedirectLink string `mapstructure:"googleLoginRedirectLink"` // frontend login page, used for error redirects
	DashboardRedirectLink   string `mapstructure:"dashboardRedirectLink"`   // frontend page opened after successful login
}
