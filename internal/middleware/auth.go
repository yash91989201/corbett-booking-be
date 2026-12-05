package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/api"
	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// AuthMiddleware checks for a database session and adds authentication data to the context.
func AuthMiddleware(authService *service.AuthService, userService *service.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hasBearerAuthorization(r) {
				// A bearer request never falls back to cookies. An invalid token
				// continues unauthenticated, so CSRFProtection may skip it safely.
				session, token, err := authenticateBearer(r, authService)
				if err != nil {
					next.ServeHTTP(w, r)
					return
				}
				if session.IsImpersonating() {
					next.ServeHTTP(w, r)
					return
				}
				user, err := userService.ByID(session.UserID)
				if err != nil {
					next.ServeHTTP(w, r)
					return
				}
				user.PasswordSet = user.HasPassword()
				user.PasswordHash = nil
				ctx := ctxkeys.WithUser(r.Context(), user)
				ctx = ctxkeys.WithSession(ctx, session)
				ctx = ctxkeys.WithBearer(ctx, token)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			for _, cookieName := range []string{"impersonation_token", "session_token"} {
				cookie, err := r.Cookie(cookieName)
				if err != nil {
					continue
				}

				session, err := authService.AuthenticateSession(cookie.Value)
				if err != nil {
					authService.ClearCookie(w, cookieName)
					continue
				}
				if (cookieName == "impersonation_token") != session.IsImpersonating() {
					authService.ClearCookie(w, cookieName)
					continue
				}
				user, err := userService.ByID(session.UserID)
				if err != nil {
					authService.ClearCookie(w, cookieName)
					continue
				}
				user.PasswordSet = user.HasPassword()
				user.PasswordHash = nil
				ctx := ctxkeys.WithUser(r.Context(), user)
				ctx = ctxkeys.WithSession(ctx, session)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func WithWorkspace(workspaceService *service.WorkspaceService, subscriptionService *service.SubscriptionService) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user := ctxkeys.User(r.Context())
			if user == nil {
				renderAuthError(w, r, http.StatusUnauthorized, "Sign in required", "Sign in to open this workspace.")
				return
			}
			workspace, member, err := workspaceService.BySlugForUser(r.PathValue("workspaceSlug"), user.ID)
			if err != nil {
				if errors.Is(err, repository.ErrWorkspaceNotFound) || errors.Is(err, repository.ErrWorkspaceMemberNotFound) {
					renderAuthError(w, r, http.StatusNotFound, "Workspace not found", "The requested workspace does not exist or you no longer have access.")
					return
				}
				slog.Error("workspace could not be loaded", "error", err, "user_id", user.ID)
				renderAuthError(w, r, http.StatusInternalServerError, "Workspace unavailable", "The workspace could not be loaded. Please try again.")
				return
			}
			subscription, err := subscriptionService.EnsureSubscription(workspace.ID)
			if err != nil {
				slog.Error("workspace subscription could not be loaded", "error", err, "workspace_id", workspace.ID)
				renderAuthError(w, r, http.StatusInternalServerError, "Workspace unavailable", "The workspace subscription could not be loaded. Please try again.")
				return
			}
			workspaces, err := workspaceService.ListForUser(user.ID)
			if err != nil {
				slog.Error("workspaces could not be loaded", "error", err, "user_id", user.ID)
				renderAuthError(w, r, http.StatusInternalServerError, "Workspaces unavailable", "Your workspaces could not be loaded. Please try again.")
				return
			}
			ctx := ctxkeys.WithWorkspace(r.Context(), workspace)
			ctx = ctxkeys.WithWorkspaceMember(ctx, member)
			ctx = ctxkeys.WithWorkspaces(ctx, workspaces)
			ctx = ctxkeys.WithSubscription(ctx, subscription)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	}
}

func renderAuthError(w http.ResponseWriter, r *http.Request, status int, title, description string) {
	api.Error(w, status, api.CodeForStatus(status), description)
}
