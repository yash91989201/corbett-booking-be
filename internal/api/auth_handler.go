package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/service"
	"github.com/yash91989201/corbett-booking-be/internal/validation"
)

// AuthHandler serves sign-in, onboarding, logout and the account summary.
type AuthHandler struct {
	authService      *service.AuthService
	userService      *service.UserService
	workspaceService *service.WorkspaceService
	invitations      InvitationCookie
}

func NewAuthHandler(authService *service.AuthService, userService *service.UserService, workspaceService *service.WorkspaceService, invitations InvitationCookie) *AuthHandler {
	return &AuthHandler{authService: authService, userService: userService, workspaceService: workspaceService, invitations: invitations}
}

// onboardingRequest carries the name and, for people who arrive through a
// workspace invitation, the invitation token.
type onboardingRequest struct {
	Name            string `json:"name"`
	InvitationToken string `json:"invitation_token"`
}

type onboardingResponse struct {
	User      User       `json:"user"`
	Workspace *Workspace `json:"workspace"`
}

// CompleteOnboarding sets the name of a new account and creates its default
// workspace when the user has none yet. An available invitation for the
// account's email address skips the default workspace, like the pending
// invitation of the web sign-in, because the account joins that workspace
// next. Without invitation_token the pending_invitation
// cookie of the invitation page counts.
func (h *AuthHandler) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	user := ctxkeys.User(r.Context())
	var request onboardingRequest
	if !Decode(w, r, &request) {
		return
	}
	err := validation.ValidateName(request.Name)
	if err != nil {
		ValidationError(w, map[string]string{"name": FieldMessage(err)})
		return
	}

	token := request.InvitationToken
	if token == "" {
		token = h.pendingInvitation(w, r, user.Email)
	}
	createDefault := !h.invitedTo(token, user.Email)
	workspace, err := h.authService.CompleteOnboarding(user.ID, request.Name, createDefault)
	if err != nil {
		slog.Error("onboarding failed", "error", err, "user_id", user.ID)
		ServiceError(w, err)
		return
	}

	updatedUser, err := h.userService.ByID(user.ID)
	if err != nil {
		ServiceError(w, err)
		return
	}
	response := onboardingResponse{User: NewUser(updatedUser)}
	if workspace != nil {
		created := NewWorkspace(workspace)
		response.Workspace = &created
	}
	JSON(w, http.StatusOK, response)
}

// invitedTo reports whether token names an available invitation for email.
// Unknown, used, revoked, expired and foreign invitations count as none.
func (h *AuthHandler) invitedTo(token, email string) bool {
	if token == "" {
		return false
	}
	invitation, err := h.workspaceService.WorkspaceInvitation(token)
	if err != nil {
		return false
	}
	return strings.EqualFold(invitation.Email, email)
}

// pendingInvitation returns the token of the pending_invitation cookie when
// it names an available invitation for email. Otherwise it clears the cookie
// and returns "".
func (h *AuthHandler) pendingInvitation(w http.ResponseWriter, r *http.Request, email string) string {
	token := h.invitations.Token(r)
	if token == "" {
		return ""
	}
	if !h.invitedTo(token, email) {
		h.invitations.Clear(w)
		return ""
	}
	return token
}

type accountResponse struct {
	User               User         `json:"user"`
	OnboardingRequired bool         `json:"onboarding_required"`
	Workspaces         []Membership `json:"workspaces"`
	IsAdmin            bool         `json:"is_admin"`
	PendingInvitation  *string      `json:"pending_invitation"`
	AvatarURL          *string      `json:"avatar_url"`
}

// Account returns the signed-in user, whether onboarding is still open, the
// workspaces the user belongs to, and whether the session belongs to an
// operator. Subscriptions belong to workspaces and are read through the
// workspace billing endpoint. pending_invitation is the token of an
// invitation this browser opened before signing in, so the app can return
// to it.
func (h *AuthHandler) Account(w http.ResponseWriter, r *http.Request) {
	user := ctxkeys.User(r.Context())
	memberships, err := h.workspaceService.ListForUser(user.ID)
	if err != nil {
		ServiceError(w, err)
		return
	}
	var pending *string
	token := h.pendingInvitation(w, r, user.Email)
	if token != "" {
		pending = &token
	}
	JSON(w, http.StatusOK, accountResponse{
		User:               NewUser(user),
		OnboardingRequired: user.Name == "",
		Workspaces:         NewMemberships(visibleMemberships(r, memberships)),
		IsAdmin:            ctxkeys.IsAdmin(r.Context()),
		PendingInvitation:  pending,
		AvatarURL:          avatarURL(user),
	})
}
