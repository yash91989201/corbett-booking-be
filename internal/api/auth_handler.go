package api

import (
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// AuthHandler serves sign-in, logout and the account summary.
type AuthHandler struct {
	authService *service.AuthService
	userService *service.UserService
}

func NewAuthHandler(authService *service.AuthService, userService *service.UserService) *AuthHandler {
	return &AuthHandler{authService: authService, userService: userService}
}

// Account returns the signed-in user. Both normal and restricted sessions
// may read it.
func (h *AuthHandler) Account(w http.ResponseWriter, r *http.Request) {
	user := ctxkeys.User(r.Context())
	JSON(w, http.StatusOK, UserResponse{User: NewUser(user)})
}
