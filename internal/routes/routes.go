package routes

import (
	"io/fs"
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/api"
	"github.com/yash91989201/corbett-booking-be/internal/app"
	"github.com/yash91989201/corbett-booking-be/internal/middleware"
	"github.com/yash91989201/corbett-booking-be/web"
)

// SetupRoutes serves the JSON API and the embedded SvelteKit app on one
// origin. Server paths stay explicit routes, unknown paths under /api/ answer
// the JSON 404, and every other path is a file or a page of the app.
func SetupRoutes(app *app.App) http.Handler {
	clientIPs := middleware.NewClientIPResolver(app.Cfg.TrustedProxyCIDRs)
	securityHeaderConfig := middleware.SecurityHeadersConfig{
		RobotsNoIndex: app.Cfg.RobotsNoIndex,
	}
	securityHeaders := func(next http.Handler) http.Handler {
		return middleware.SecurityHeaders(securityHeaderConfig, next)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })

	rateLimiter := middleware.RateLimitAuth(clientIPs)
	authEmailRateLimiter := middleware.RateLimitAuthEmail(clientIPs)
	emailChanges := middleware.RateLimitUserEmailChanges()
	// API and MCP invitations share one budget.
	invitationLimiter := middleware.NewWorkspaceInvitationLimiter()
	mux.HandleFunc("POST /webhooks/payment", api.PaymentWebhook(app.PaymentService))

	invitationCookie := api.NewInvitationCookie(app.Cfg.IsProduction())
	apiHandlers := api.Handlers{
		Meta:        api.NewMetaHandler(app.Cfg.SupportEmail),
		Auth:        api.NewAuthHandler(app.AuthService, app.UserService, app.WorkspaceService, invitationCookie),
		Account:     api.NewAccountHandler(app.AuthService, app.UserService, app.FileService),
		Sessions:    api.NewSessionsHandler(app.AuthService),
		Tokens:      api.NewAPITokensHandler(app.APITokenService),
		Billing:     api.NewBillingHandler(app.PaymentService, app.WorkspaceService),
		Admin:       api.NewAdminHandler(app.AdminService),
		Workspaces:  api.NewWorkspaceHandler(app.WorkspaceService),
		Invitations: api.NewWorkspaceInvitationHandler(app.WorkspaceService, invitationCookie),
	}
	apiMiddleware := api.Middleware{
		RequireAuth:           middleware.RequireAuthAPI,
		RequireOnboarded:      middleware.RequireOnboardedAPI,
		RateLimitAuth:         rateLimiter,
		RateLimitAuthEmail:    authEmailRateLimiter,
		RateLimitEmailChanges: emailChanges,
		RequireAdmin:          middleware.RequireAdminAPI,
		Workspace: func(next http.HandlerFunc) http.HandlerFunc {
			return middleware.RequireOnboardedAPI(middleware.WithWorkspaceAPI(app.WorkspaceService, app.SubscriptionService)(next))
		},
		RateLimitInvitations: middleware.RateLimitWorkspaceInvitations(invitationLimiter),
	}
	for _, route := range api.Routes(apiHandlers, apiMiddleware) {
		mux.HandleFunc(route.Pattern, route.Handler)
	}
	mux.HandleFunc("/api/", middleware.APINotFound)
	build, _ := fs.Sub(web.Build, "build")
	spa := NewSPA(build, SPAConfig{
		S3Endpoint: app.Cfg.S3Endpoint,
	})
	mux.Handle("/", middleware.Gzip(spa))

	return middleware.Chain(
		mux,
		securityHeaders,
		middleware.RequestLogging(app.Cfg.LogHTTP, clientIPs),
		middleware.CORS(app.Cfg.CORSAllowedOrigins),
		middleware.CSRFProtection(app.Cfg.IsProduction(), clientIPs),
		middleware.AuthMiddleware(app.AuthService, app.UserService),
		middleware.APITokenAuth(app.APITokenService, app.UserService),
		middleware.BlockImpersonatedWrites,
		middleware.AdminContext(app.AdminService),
	)
}
