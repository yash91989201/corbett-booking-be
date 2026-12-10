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
// origin.
func SetupRoutes(app *app.App) http.Handler {
	clientIPs := middleware.NewClientIPResolver(app.Cfg.TrustedProxyCIDRs)
	securityHeaders := func(next http.Handler) http.Handler {
		return middleware.SecurityHeaders(middleware.SecurityHeadersConfig{
			RobotsNoIndex: app.Cfg.RobotsNoIndex,
		}, next)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })

	handlers := api.Handlers{
		Meta:    api.NewMetaHandler(app.Cfg.SupportEmail),
		Auth:    api.NewAuthHandler(app.AuthService, app.UserService),
		Account: api.NewAccountHandler(app.AuthService, app.UserService, app.AccountService),
		Staff:   api.NewStaffHandler(app.AccountService),
		Booking: api.NewBookingHandler(app.BookingService),
		Catalog: api.NewCatalogHandler(app.CatalogService),
	}
	routeMiddleware := api.Middleware{
		RequireAuth:   middleware.RequireAuthAPI,
		RateLimitAuth: middleware.RateLimitAuth(clientIPs),
	}
	for _, route := range api.Routes(handlers, routeMiddleware) {
		mux.HandleFunc(route.Pattern, route.Handler)
	}
	mux.HandleFunc("/api/", middleware.APINotFound)

	build, _ := fs.Sub(web.Build, "build")
	spa := NewSPA(build)
	mux.Handle("/", middleware.Gzip(spa))

	return middleware.Chain(
		mux,
		securityHeaders,
		middleware.RequestLogging(app.Cfg.LogHTTP, clientIPs),
		middleware.CORS(app.Cfg.CORSAllowedOrigins),
		middleware.CSRFProtection(app.Cfg.IsProduction(), clientIPs),
		middleware.AuthMiddleware(app.AuthService, app.UserService),
	)
}
